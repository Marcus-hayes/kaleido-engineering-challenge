package outbox

import (
	"context"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/rs/zerolog/log"

	"github.com/Marcus-hayes/kaleido-engineering-challenge/pkg/blockchain"
)

type Worker struct {
	repo         Repository
	txService    *blockchain.TransactionService
	pollInterval time.Duration
	batchSize    int
}

func NewWorker(repo Repository, txService *blockchain.TransactionService) *Worker {
	return &Worker{
		repo:         repo,
		txService:    txService,
		pollInterval: 2 * time.Second,
		batchSize:    10,
	}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	w.processBatch(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.processBatch(ctx)
		}
	}
}

func (w *Worker) processBatch(ctx context.Context) error {
	events, err := w.repo.ClaimBatch(ctx, w.batchSize)
	if err != nil {
		log.Error().Err(err).Msg("Failed to claim batch")
		return fmt.Errorf("claim outbox events: %w", err)
	}
	for _, event := range events {
		log.Info().
			Str("event_id", event.ID.String()).
			Str("operation", string(event.Operation)).
			Msg("Processing outbox event")

		if err := w.processEvent(ctx, event); err != nil {
			log.Error().
				Err(err).
				Str("event_id", event.ID.String()).
				Str("operation", string(event.Operation)).
				Msg("outbox event processing failed")

			if markErr := w.repo.MarkFailed(ctx, event.ID, err.Error(), retryDelay(event.Attempts)); markErr != nil {
				log.Error().
					Err(markErr).
					Str("event_id", event.ID.String()).
					Msg("failed to mark outbox event")
			}

			continue
		}
		log.Info().
			Str("event_id", event.ID.String()).
			Str("operation", string(event.Operation)).
			Msg("Completed processing of outbox event")
	}

	return nil
}

func (w *Worker) processEvent(ctx context.Context, event Event) error {
	switch event.Operation {
	case OutboxOperationAudit:
		return w.submitAuditEvent(ctx, event)

	case OutboxOperationNFTMint:
		return w.mintWorkOrderNFT(ctx, event)

	case OutboxOperationNFTTransfer:
		return w.transferWorkOrderNFT(ctx, event)

	case OutboxOperationNFTBurn:
		return w.burnWorkOrderNFT(ctx, event)

	default:
		return fmt.Errorf(
			"unsupported outbox operation: %s",
			event.Operation,
		)
	}
}

func (w *Worker) submitAuditEvent(ctx context.Context, event Event) error {
	eventIDHash, err := toBytes32(event.EventIDHash)
	if err != nil {
		return fmt.Errorf("invalid event ID hash: %w", err)
	}

	workOrderHash, err := toBytes32(event.WorkOrderIDHash)
	if err != nil {
		return fmt.Errorf("invalid work order hash: %w", err)
	}

	payloadHash, err := toBytes32(event.PayloadHash)
	if err != nil {
		return fmt.Errorf("invalid payload hash: %w", err)
	}
	tx, err := w.txService.Submit(
		ctx,
		func(opts *bind.TransactOpts) (*types.Transaction, error) {
			return w.txService.AuditContract.RecordWorkOrderEvent(
				opts,
				eventIDHash,
				workOrderHash,
				uint8(event.ContractEventType),
				payloadHash,
			)
		},
	)
	if err != nil {
		return fmt.Errorf("submit audit event: %w", err)
	}

	if err := w.repo.MarkSubmitted(
		ctx,
		event.ID,
		tx.Hash().Hex(),
	); err != nil {
		return fmt.Errorf("mark audit event submitted: %w", err)
	}

	return nil
}

func (w *Worker) mintWorkOrderNFT(ctx context.Context, event Event) error {
	workOrderHash, err := toBytes32(event.WorkOrderIDHash)
	if err != nil {
		return fmt.Errorf("invalid work order hash: %w", err)
	}
	recipient := w.txService.Signer.Auth.From

	tx, err := w.txService.Submit(
		ctx,
		func(opts *bind.TransactOpts) (*types.Transaction, error) {
			return w.txService.NFTContract.MintWorkOrder(
				opts,
				workOrderHash,
				recipient,
			)
		},
	)

	if err != nil {
		return fmt.Errorf("mint work order NFT: %w", err)
	}

	if err := w.repo.MarkSubmitted(
		ctx,
		event.ID,
		tx.Hash().Hex(),
	); err != nil {
		return fmt.Errorf("mark mint event submitted: %w", err)
	}

	log.Info().
		Str("work_order_id", event.WorkOrderID.String()).
		Str("token_transaction", tx.Hash().Hex()).
		Msg("work order NFT minted")

	return nil
}

func (w *Worker) transferWorkOrderNFT(ctx context.Context, event Event) error {
	if event.TokenID == nil || event.TokenID.Sign() <= 0 {
		return fmt.Errorf("missing NFT token ID")
	}

	if event.RecipientAddress == nil || !common.IsHexAddress(*event.RecipientAddress) {
		return fmt.Errorf("invalid NFT recipient address")
	}

	recipient := common.HexToAddress(*event.RecipientAddress)
	fmt.Println(recipient)
	tokenID := *event.TokenID
	tx, err := w.txService.Submit(
		ctx,
		func(opts *bind.TransactOpts) (*types.Transaction, error) {
			return w.txService.NFTContract.TransferWorkOrder(
				opts,
				&tokenID,
				recipient,
			)
		},
	)
	if err != nil {
		return fmt.Errorf("submit NFT transfer: %w", err)
	}
	if err := w.repo.MarkSubmitted(
		ctx,
		event.ID,
		tx.Hash().Hex(),
	); err != nil {
		return fmt.Errorf("mark transfer event submitted: %w", err)
	}
	return nil
}

func (w *Worker) burnWorkOrderNFT(ctx context.Context, event Event) error {
	if event.TokenID == nil || event.TokenID.Sign() <= 0 {
		return fmt.Errorf("invalid NFT token ID")
	}
	tokenID := *event.TokenID
	tx, err := w.txService.Submit(
		ctx,
		func(opts *bind.TransactOpts) (*types.Transaction, error) {
			return w.txService.NFTContract.BurnWorkOrder(opts, &tokenID)
		},
	)
	if err != nil {
		return fmt.Errorf("burn work order NFT: %w", err)
	}

	return w.repo.MarkSubmitted(
		ctx,
		event.ID,
		tx.Hash().Hex(),
	)
}

func retryDelay(attempt int) time.Duration {
	delay := 5 * time.Second

	for i := 1; i < attempt; i++ {
		delay *= 2
		if delay >= 5*time.Minute {
			return 5 * time.Minute
		}
	}

	return delay
}

func toBytes32(value []byte) ([32]byte, error) {
	var result [32]byte

	if len(value) != 32 {
		return result, fmt.Errorf(
			"expected 32 bytes, got %d",
			len(value),
		)
	}

	copy(result[:], value)

	return result, nil
}
