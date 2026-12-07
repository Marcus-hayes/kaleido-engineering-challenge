package indexer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	GetCheckpoint(ctx context.Context, chainID int64) (*Checkpoint, error)
	SaveBatch(ctx context.Context, events []IndexedEvent, checkpoint Checkpoint) error
}

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) GetCheckpoint(ctx context.Context, chainID int64) (*Checkpoint, error) {
	query := `
        SELECT chain_id, last_block, last_block_hash
        FROM indexer_checkpoints
        WHERE chain_id = $1
    `

	var checkpoint Checkpoint
	err := r.db.QueryRow(ctx, query, chainID).Scan(
		&checkpoint.ChainID,
		&checkpoint.LastBlock,
		&checkpoint.LastBlockHash,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("get indexer checkpoint: %w", err)
	}

	return &checkpoint, nil
}

func (r *PostgresRepository) SaveBatch(ctx context.Context, events []IndexedEvent, checkpoint Checkpoint) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin indexer transaction: %w", err)
	}
	defer tx.Rollback(ctx)
	for _, event := range events {
		switch event.Type {
		case IndexedEventAudit:
			if event.Audit == nil {
				return errors.New("audit event data is nil")
			}
			if err := r.saveAuditEvent(ctx, tx, *event.Audit); err != nil {
				return fmt.Errorf("save audit event: %w", err)
			}

		case IndexedEventNFTMinted:
			if event.NFTMinted == nil {
				return errors.New("NFT mint event data is nil")
			}
			if err := r.saveNFTMintedEvent(ctx, tx, *event.NFTMinted); err != nil {
				return fmt.Errorf("save NFT mint event: %w", err)
			}

		case IndexedEventNFTTransfered:
			if event.NFTTransfered == nil {
				return errors.New("NFT transfer event data is nil")
			}
			if err := r.saveNFTTransferEvent(ctx, tx, *event.NFTTransfered); err != nil {
				return fmt.Errorf("save NFT transfer event: %w", err)
			}

		case IndexedEventNFTBurned:
			if event.NFTBurned == nil {
				return errors.New("NFT burn event data is nil")
			}

			if err := r.saveNFTBurnEvent(ctx, tx, *event.NFTBurned); err != nil {
				return fmt.Errorf("save NFT burn event: %w", err)
			}

		default:
			return fmt.Errorf("unsupported indexed event type: %s", event.Type)
		}
	}

	if err := r.saveCheckpoint(ctx, tx, checkpoint); err != nil {
		return fmt.Errorf("save indexer checkpoint: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit indexed batch: %w", err)
	}

	return nil
}

func (r *PostgresRepository) saveAuditEvent(ctx context.Context, tx pgx.Tx, e WorkOrderEvent) error {
	// Look up the expected outbox event.
	const lookupQuery = `
        SELECT
            id,
            event_id,
            work_order_id,
            event_id_hash,
            work_order_id_hash,
            contract_event_type,
            payload_hash
        FROM blockchain_outbox
        WHERE event_id_hash = $1
        FOR UPDATE
    `

	var (
		outboxID          uuid.UUID
		eventID           uuid.UUID
		workOrderID       uuid.UUID
		expectedEventHash []byte
		expectedOrderHash []byte
		expectedEventType int16
		expectedPayload   []byte
	)

	err := tx.QueryRow(
		ctx,
		lookupQuery,
		e.EventIDHash[:],
	).Scan(
		&outboxID,
		&eventID,
		&workOrderID,
		&expectedEventHash,
		&expectedOrderHash,
		&expectedEventType,
		&expectedPayload,
	)

	// Determine verification status.
	verificationStatus := "unmatched"
	matched := false

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("lookup outbox event: %w", err)
	}

	if err == nil {
		matched = true
		if bytes.Equal(expectedEventHash, e.EventIDHash[:]) &&
			bytes.Equal(expectedOrderHash, e.WorkOrderIDHash[:]) &&
			uint8(expectedEventType) == e.EventType &&
			bytes.Equal(expectedPayload, e.PayloadHash[:]) {
			verificationStatus = "verified"
		} else {
			verificationStatus = "mismatch"
		}
	}

	// Insert the indexed blockchain event.
	const insertQuery = `
        INSERT INTO indexed_chain_events (
            chain_id,
            event_id,
            work_order_id,
            event_id_hash,
            work_order_id_hash,
            event_type,
            actor_address,
            payload_hash,
            event_timestamp,
            transaction_hash,
            block_number,
            block_hash,
            log_index,
            verification_status
        )
        VALUES (
            $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
        )
        ON CONFLICT (chain_id, transaction_hash, log_index)
        DO NOTHING
    `

	var indexedEventID *uuid.UUID
	var indexedWorkOrderID *uuid.UUID

	if matched {
		indexedEventID = &eventID
		indexedWorkOrderID = &workOrderID
	}
	_, err = tx.Exec(
		ctx,
		insertQuery,
		e.ChainID,
		indexedEventID,
		indexedWorkOrderID,
		e.EventIDHash[:],
		e.WorkOrderIDHash[:],
		e.EventType,
		e.Actor,
		e.PayloadHash[:],
		e.Timestamp,
		e.TxHash,
		e.BlockNumber,
		e.BlockHash.Hex(),
		e.LogIndex,
		verificationStatus,
	)
	if err != nil {
		return fmt.Errorf("insert indexed chain event: %w", err)
	}

	// Confirm the outbox event only when every field matches.
	if verificationStatus == "verified" {
		const confirmQuery = `
            UPDATE blockchain_outbox
            SET
                status = 'confirmed',
                tx_hash = $2,
				confirmed_at = COALESCE(confirmed_at, NOW()),
                submitted_at = COALESCE(submitted_at, NOW()),
                locked_at = NULL,
                last_error = NULL
            WHERE id = $1
              AND status IN ('submitted', 'failed', 'processing')
        `

		tag, err := tx.Exec(
			ctx,
			confirmQuery,
			outboxID,
			e.TxHash,
		)
		if err != nil {
			return fmt.Errorf("confirm outbox event: %w", err)
		}

		if tag.RowsAffected() == 0 {
			// The record may already be confirmed.
			// Any other state should be checked.
			const statusQuery = `
                SELECT status
                FROM blockchain_outbox
                WHERE id = $1
            `

			var status string

			if err := tx.QueryRow(
				ctx,
				statusQuery,
				outboxID,
			).Scan(&status); err != nil {
				return fmt.Errorf("check outbox status: %w", err)
			}

			if status != "confirmed" {
				return fmt.Errorf(
					"cannot confirm outbox event %s: unexpected status %q",
					outboxID,
					status,
				)
			}
		}
	}

	return nil
}

func (r *PostgresRepository) saveCheckpoint(ctx context.Context, tx pgx.Tx, checkpoint Checkpoint) error {
	const query = `
        INSERT INTO indexer_checkpoints (
            chain_id,
            last_block,
            last_block_hash,
            updated_at
        )
        VALUES ($1, $2, $3, NOW())
        ON CONFLICT (chain_id)
        DO UPDATE SET
            last_block = EXCLUDED.last_block,
            last_block_hash = EXCLUDED.last_block_hash,
            updated_at = NOW()
    `

	_, err := tx.Exec(
		ctx,
		query,
		checkpoint.ChainID,
		checkpoint.LastBlock,
		checkpoint.LastBlockHash,
	)
	if err != nil {
		return fmt.Errorf("upsert indexer checkpoint: %w", err)
	}

	return nil
}

func (r *PostgresRepository) saveNFTMintedEvent(ctx context.Context, tx pgx.Tx, e NFTMintEvent) error {
	if e.TokenID == nil || e.TokenID.Sign() < 0 {
		return errors.New("invalid NFT token ID")
	}
	tokenID := e.TokenID.String()

	// Find the NFT mint request created by the API
	const lookupQuery = `
        SELECT id, work_order_id, work_order_id_hash
        FROM blockchain_outbox
        WHERE operation = 'nft_mint'
          AND work_order_id_hash = $1
        FOR UPDATE
    `

	var (
		outboxID          uuid.UUID
		workOrderID       uuid.UUID
		expectedOrderHash []byte
	)

	err := tx.QueryRow(ctx, lookupQuery, e.WorkOrderIDHash[:]).Scan(
		&outboxID,
		&workOrderID,
		&expectedOrderHash,
	)

	matched := false

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("lookup NFT mint outbox event: %w", err)
	}

	if err == nil {
		if !bytes.Equal(expectedOrderHash, e.WorkOrderIDHash[:]) {
			return errors.New("NFT mint work-order hash mismatch")
		}
		matched = true
	}

	// Persist the on-chain mint event
	const insertQuery = `
        INSERT INTO indexed_nft_events (
            chain_id,
            event_type,
            work_order_id,
            work_order_id_hash,
            token_id,
            to_address,
            transaction_hash,
            block_number,
            block_hash,
            log_index
        )
        VALUES ($1, 'minted', $2, $3, $4, $5, $6, $7, $8, $9)
        ON CONFLICT (chain_id, transaction_hash, log_index)
        DO NOTHING
    `

	var indexedWorkOrderID *uuid.UUID
	if matched {
		indexedWorkOrderID = &workOrderID
	}

	_, err = tx.Exec(
		ctx,
		insertQuery,
		e.ChainID,
		indexedWorkOrderID,
		e.WorkOrderIDHash[:],
		tokenID,
		e.To.Hex(),
		e.TxHash.Hex(),
		int64(e.BlockNumber),
		e.BlockHash.Hex(),
		int64(e.LogIndex),
	)
	if err != nil {
		return fmt.Errorf("insert indexed NFT mint event: %w", err)
	}

	if !matched {
		return nil
	}

	// Confirm the corresponding outbox request
	const confirmQuery = `
        UPDATE blockchain_outbox
        SET
            status = 'confirmed',
            token_id = $2,
            tx_hash = $3,
			confirmed_at = COALESCE(confirmed_at, NOW()),
            submitted_at = COALESCE(submitted_at, NOW()),
            locked_at = NULL,
            last_error = NULL
        WHERE id = $1
          AND operation = 'nft_mint'
          AND (
                status <> 'confirmed'
                OR (token_id = $2 AND tx_hash = $3)
          )
    `

	tag, err := tx.Exec(
		ctx,
		confirmQuery,
		outboxID,
		tokenID,
		e.TxHash.Hex(),
	)
	if err != nil {
		return fmt.Errorf("confirm NFT mint outbox event: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf(
			"NFT mint outbox event %s could not be confirmed; existing token or transaction may differ",
			outboxID,
		)
	}

	// Store the token ID on the work order for easy API retrieval.
	const updateWorkOrderQuery = `
        UPDATE work_orders
        SET token_id = $2
        WHERE id = $1
    `

	tag, err = tx.Exec(
		ctx,
		updateWorkOrderQuery,
		workOrderID,
		tokenID,
	)
	if err != nil {
		return fmt.Errorf("update work-order NFT token ID: %w", err)
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("work order %s was not found", workOrderID)
	}

	return nil
}

func (r *PostgresRepository) saveNFTTransferEvent(ctx context.Context, tx pgx.Tx, e NFTTransferEvent) error {
	if e.TokenID == nil || e.TokenID.Sign() < 0 {
		return errors.New("invalid NFT transfer token ID")
	}
	tokenID := e.TokenID.String()

	// Find the NFT transfer request created by the API
	const lookupQuery = `
        SELECT id, work_order_id, work_order_id_hash
        FROM blockchain_outbox
        WHERE operation = 'nft_transfer'
          AND token_id = $1
          AND tx_hash = $2
        FOR UPDATE
    `

	var (
		outboxID        uuid.UUID
		workOrderID     uuid.UUID
		workOrderIDHash []byte
	)

	err := tx.QueryRow(
		ctx,
		lookupQuery,
		tokenID,
		e.TxHash.Hex(),
	).Scan(
		&outboxID,
		&workOrderID,
		&workOrderIDHash,
	)

	matched := false

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("lookup NFT transfer outbox event: %w", err)
	}

	if err == nil {
		matched = true
	}

	if !matched {
		return nil
	}

	const insertQuery = `
        INSERT INTO indexed_nft_events (
            chain_id,
            event_type,
            work_order_id,
			work_order_id_hash,
            token_id,
            from_address,
            to_address,
            transaction_hash,
            block_number,
            block_hash,
            log_index
        )
        VALUES ($1, 'transfer', $2, $3, $4, $5, $6, $7, $8, $9, $10)
        ON CONFLICT (chain_id, transaction_hash, log_index)
        DO NOTHING
    `

	_, err = tx.Exec(
		ctx,
		insertQuery,
		e.ChainID,
		workOrderID,
		workOrderIDHash,
		tokenID,
		e.From.Hex(),
		e.To.Hex(),
		e.TxHash.Hex(),
		int64(e.BlockNumber),
		e.BlockHash.Hex(),
		int64(e.LogIndex),
	)
	if err != nil {
		return fmt.Errorf("insert indexed NFT transfer event: %w", err)
	}

	const confirmQuery = `
        UPDATE blockchain_outbox
        SET
            status = 'confirmed',
            confirmed_at = COALESCE(confirmed_at, NOW()),
            submitted_at = COALESCE(submitted_at, NOW()),
            locked_at = NULL,
            last_error = NULL
        WHERE id = $1
          AND operation = 'nft_transfer'
          AND token_id = $2
          AND tx_hash = $3
          AND status = 'submitted'
    `

	tag, err := tx.Exec(
		ctx,
		confirmQuery,
		outboxID,
		tokenID,
		e.TxHash.Hex(),
	)
	if err != nil {
		return fmt.Errorf("confirm NFT transfer outbox event: %w", err)
	}

	if tag.RowsAffected() == 0 {
		// Permit replay of an already-confirmed event
		const statusQuery = `
            SELECT status, token_id, tx_hash
            FROM blockchain_outbox
            WHERE id = $1
        `

		var (
			status        string
			storedTokenID string
			storedTxHash  string
		)

		if err := tx.QueryRow(
			ctx,
			statusQuery,
			outboxID,
		).Scan(
			&status,
			&storedTokenID,
			&storedTxHash,
		); err != nil {
			return fmt.Errorf("check NFT transfer outbox status: %w", err)
		}

		if status != "confirmed" ||
			storedTokenID != tokenID ||
			storedTxHash != e.TxHash.Hex() {
			return fmt.Errorf(
				"cannot confirm NFT transfer outbox event %s: inconsistent state",
				outboxID,
			)
		}
	}
	return nil
}

func (r *PostgresRepository) saveNFTBurnEvent(ctx context.Context, tx pgx.Tx, e NFTBurnEvent) error {
	if e.TokenID == nil || e.TokenID.Sign() <= 0 {
		return errors.New("invalid NFT burn token ID")
	}

	tokenID := e.TokenID.String()

	// Find the submitted burn request.
	const lookupQuery = `
        SELECT id, work_order_id, work_order_id_hash
        FROM blockchain_outbox
        WHERE operation = 'nft_burn'
          AND token_id = $1
          AND tx_hash = $2
        FOR UPDATE
    `

	var (
		outboxID        uuid.UUID
		workOrderID     uuid.UUID
		workOrderIDHash []byte
	)

	err := tx.QueryRow(
		ctx,
		lookupQuery,
		tokenID,
		e.TxHash.Hex(),
	).Scan(&outboxID, &workOrderID, &workOrderIDHash)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf(
				"no matching NFT burn outbox event for token %s and transaction %s",
				tokenID,
				e.TxHash.Hex(),
			)
		}

		return fmt.Errorf("lookup NFT burn outbox event: %w", err)
	}

	// Persist the indexed burn event.
	const insertQuery = `
        INSERT INTO indexed_nft_events (
            chain_id,
            event_type,
            work_order_id,
			work_order_id_hash,
            token_id,
            from_address,
            transaction_hash,
            block_number,
            block_hash,
            log_index
        )
        VALUES (
            $1, 'burned', $2, $3, $4, $5, $6, $7, $8, $9
        )
        ON CONFLICT (chain_id, transaction_hash, log_index)
        DO NOTHING
    `

	_, err = tx.Exec(
		ctx,
		insertQuery,
		e.ChainID,
		workOrderID,
		workOrderIDHash,
		tokenID,
		e.From.Hex(),
		e.TxHash.Hex(),
		int64(e.BlockNumber),
		e.BlockHash.Hex(),
		int64(e.LogIndex),
	)
	if err != nil {
		return fmt.Errorf("insert indexed NFT burn event: %w", err)
	}

	// Confirm the corresponding burn request.
	const confirmQuery = `
        UPDATE blockchain_outbox
        SET status = 'confirmed',
            confirmed_at = COALESCE(confirmed_at, NOW()),
            submitted_at = COALESCE(submitted_at, NOW()),
            locked_at = NULL,
            last_error = NULL
        WHERE id = $1
          AND operation = 'nft_burn'
          AND token_id = $2
          AND tx_hash = $3
          AND status <> 'confirmed'
    `

	tag, err := tx.Exec(
		ctx,
		confirmQuery,
		outboxID,
		tokenID,
		e.TxHash.Hex(),
	)
	if err != nil {
		return fmt.Errorf("confirm NFT burn outbox event: %w", err)
	}

	if tag.RowsAffected() == 0 {
		// Permit replay of an already-confirmed burn.
		const statusQuery = `
            SELECT status
            FROM blockchain_outbox
            WHERE id = $1
        `

		var status string
		if err := tx.QueryRow(ctx, statusQuery, outboxID).Scan(&status); err != nil {
			return fmt.Errorf("check NFT burn outbox status: %w", err)
		}

		if status != "confirmed" {
			return fmt.Errorf(
				"cannot confirm NFT burn outbox event %s: status %q",
				outboxID,
				status,
			)
		}
	}

	return nil
}
