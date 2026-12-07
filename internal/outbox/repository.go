package outbox

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, tx pgx.Tx, event Event) error
	ClaimBatch(ctx context.Context, limit int) ([]Event, error)
	MarkSubmitted(ctx context.Context, id uuid.UUID, txHash string) error
	MarkFailed(ctx context.Context, id uuid.UUID, msg string, retryAfter time.Duration) error
	RecoverStale(ctx context.Context, staleAfter time.Duration) error
}

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, tx pgx.Tx, event Event) error {
	if tx == nil {
		return fmt.Errorf("database transaction is required")
	}

	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}

	if event.Status == "" {
		event.Status = "pending"
	}

	if event.WorkOrderID == uuid.Nil {
		return fmt.Errorf("work order ID is required")
	}

	if event.Operation == OutboxOperationNFTTransfer ||
		event.Operation == OutboxOperationNFTBurn {
		if event.TokenID == nil || event.TokenID.Sign() <= 0 {
			return fmt.Errorf("valid NFT token ID is required for %s", event.Operation)
		}
	}

	const query = `
        INSERT INTO blockchain_outbox (
            id,
            event_id,
            event_id_hash,
            work_order_id,
            work_order_id_hash,
            event_type,
            contract_event_type,
            payload_hash,
            operation,
			token_id,
            status,
			recipient_address
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
    `

	_, err := tx.Exec(ctx, query,
		event.ID,
		event.EventID,
		event.EventIDHash,
		event.WorkOrderID,
		event.WorkOrderIDHash,
		event.EventType,
		event.ContractEventType,
		event.PayloadHash,
		event.Operation,
		event.TokenID,
		event.Status,
		event.RecipientAddress,
	)
	if err != nil {
		return fmt.Errorf("insert outbox event: %w", err)
	}

	return nil
}

func (r *PostgresRepository) ClaimBatch(ctx context.Context, limit int) ([]Event, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("claim batch limit must be positive")
	}
	// Get pending and failed outbox events to process
	const query = `
        WITH candidates AS (
            SELECT current.id
            FROM blockchain_outbox AS current
            WHERE current.status IN ('pending', 'failed')
				AND current.next_attempt_at <= NOW()
				AND (
					current.operation NOT IN ('nft_transfer', 'nft_burn')
					OR current.token_id IS NOT NULL
				)
             	AND (
					current.operation <> 'nft_transfer'
					OR NOT EXISTS (
						SELECT 1
						FROM blockchain_outbox AS earlier
						WHERE earlier.operation = 'nft_transfer'
							AND earlier.work_order_id = current.work_order_id
							AND (earlier.created_at, earlier.id)
								< (current.created_at, current.id)
							AND earlier.status <> 'confirmed'
                  	)
				)
            ORDER BY current.created_at, current.id
			LIMIT $1
			FOR UPDATE OF current SKIP LOCKED
        )
        UPDATE blockchain_outbox AS o
        SET
            status = 'processing',
            locked_at = NOW(),
            attempts = o.attempts + 1
        FROM candidates
        WHERE o.id = candidates.id
        RETURNING
            o.id,
            o.operation,
            o.event_id,
            o.event_id_hash,
            o.work_order_id,
            o.work_order_id_hash,
            o.event_type,
			o.recipient_address,
            o.contract_event_type,
            o.payload_hash,
            o.status,
            o.tx_hash,
            o.attempts,
            o.next_attempt_at,
            o.locked_at,
            o.last_error,
            o.created_at,
            o.submitted_at,
            o.token_id::text
    `

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin claim transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("claim outbox events: %w", err)
	}
	defer rows.Close()

	events := make([]Event, 0, limit)

	for rows.Next() {
		var event Event
		var tokenID pgtype.Text

		err := rows.Scan(
			&event.ID,
			&event.Operation,
			&event.EventID,
			&event.EventIDHash,
			&event.WorkOrderID,
			&event.WorkOrderIDHash,
			&event.EventType,
			&event.RecipientAddress,
			&event.ContractEventType,
			&event.PayloadHash,
			&event.Status,
			&event.TxHash,
			&event.Attempts,
			&event.NextAttemptAt,
			&event.LockedAt,
			&event.LastError,
			&event.CreatedAt,
			&event.SubmittedAt,
			&tokenID,
		)
		if err != nil {
			return nil, fmt.Errorf("scan claimed outbox event: %w", err)
		}

		if tokenID.Valid {
			event.TokenID = new(big.Int)

			if _, ok := event.TokenID.SetString(tokenID.String, 10); !ok {
				return nil, fmt.Errorf(
					"parse token ID for outbox event %s: invalid numeric value %q",
					event.ID,
					tokenID.String,
				)
			}
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate claimed outbox events: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit claim transaction: %w", err)
	}

	return events, nil
}

func (r *PostgresRepository) MarkSubmitted(ctx context.Context, id uuid.UUID, txHash string) error {
	const query = `
        UPDATE blockchain_outbox
        SET
            status = 'submitted',
            tx_hash = $2,
            submitted_at = COALESCE(submitted_at, NOW()),
            locked_at = NULL,
            last_error = NULL
        WHERE id = $1
          AND status = 'processing'
    `
	result, err := r.db.Exec(ctx, query, id, txHash)
	if err != nil {
		return fmt.Errorf("mark outbox event submitted: %w", err)
	}
	if result.RowsAffected() == 1 {
		return nil
	}

	var status string
	err = r.db.QueryRow(ctx, `SELECT status FROM blockchain_outbox WHERE id = $1`, id).Scan(&status)
	if err != nil {
		return fmt.Errorf("check outbox event status: %w", err)
	}

	if status == "confirmed" {
		return nil
	}

	return fmt.Errorf(
		"cannot mark outbox event %s submitted: current status is %q",
		id, status,
	)
}

func (r *PostgresRepository) MarkFailed(ctx context.Context, id uuid.UUID, msg string, retryAfter time.Duration) error {
	const query = `
        UPDATE blockchain_outbox
        SET
            status = 'failed',
            last_error = $1,
            next_attempt_at = NOW() + $2::interval,
            locked_at = NULL
        WHERE id = $3
          AND status = 'processing'
    `

	result, err := r.db.Exec(
		ctx,
		query,
		msg,
		retryAfter.String(),
		id,
	)
	if err != nil {
		return fmt.Errorf("mark outbox event failed: %w", err)
	}

	if result.RowsAffected() == 0 {
		var status string
		err := r.db.QueryRow(ctx,
			`SELECT status FROM blockchain_outbox WHERE id = $1`,
			id,
		).Scan(&status)

		if err != nil {
			return fmt.Errorf("get outbox event status: %w", err)
		}

		if status == "confirmed" {
			return nil
		}

		return fmt.Errorf(
			"cannot mark outbox event %s failed: status is %s",
			id,
			status,
		)
	}

	return nil
}

func (r *PostgresRepository) RecoverStale(ctx context.Context, staleAfter time.Duration) error {
	query := `
        UPDATE blockchain_outbox
        SET
            status = 'failed',
            locked_at = NULL,
            next_attempt_at = NOW(),
            last_error = 'worker lease expired'
        WHERE status = 'processing'
          AND locked_at < NOW() - $1::interval
    `

	_, err := r.db.Exec(ctx, query, staleAfter.String())
	if err != nil {
		return fmt.Errorf("recover stale outbox events: %w", err)
	}

	return nil
}
