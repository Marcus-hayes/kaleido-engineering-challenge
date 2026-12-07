package outbox

import (
	"context"
	"errors"
	"fmt"

	"github.com/Marcus-hayes/kaleido-engineering-challenge/pkg"
	"github.com/ethereum/go-ethereum/common"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreateEvent(ctx context.Context, tx pgx.Tx, input Input) error {
	if input.Operation == "" {
		return errors.New("outbox event operation is required")
	}
	if input.EventID == uuid.Nil {
		return errors.New("event ID is required")
	}

	if input.WorkOrderID == uuid.Nil {
		return errors.New("work order ID is required")
	}

	if input.EventType == "" {
		return errors.New("event type is required")
	}

	if len(input.PayloadHash) != 32 {
		return errors.New("payload hash must be 32 bytes")
	}
	eventIDHash := pkg.UUIDToBytes32(input.EventID)
	workOrderIDHash := pkg.UUIDToBytes32(input.WorkOrderID)

	event := Event{
		ID:                uuid.New(),
		TokenID:           input.TokenID,
		EventID:           input.EventID,
		EventIDHash:       eventIDHash[:],
		WorkOrderID:       input.WorkOrderID,
		WorkOrderIDHash:   workOrderIDHash[:],
		EventType:         input.EventType,
		ContractEventType: input.ContractEventType,
		PayloadHash:       input.PayloadHash,
		Operation:         input.Operation,
		RecipientAddress:  input.RecipientAddress,
	}

	switch event.Operation {
	case OutboxOperationAudit:
		if event.EventID == uuid.Nil {
			return fmt.Errorf("audit event ID is required")
		}
		if len(event.EventIDHash) != 32 ||
			len(event.WorkOrderIDHash) != 32 ||
			len(event.PayloadHash) != 32 {
			return fmt.Errorf("audit hashes must be 32 bytes")
		}

	case OutboxOperationNFTMint, OutboxOperationNFTBurn:
		if len(event.WorkOrderIDHash) != 32 {
			return fmt.Errorf("work order ID hash must be 32 bytes")
		}

	case OutboxOperationNFTTransfer:
		if len(event.WorkOrderIDHash) != 32 {
			return fmt.Errorf("work order ID hash must be 32 bytes")
		}
		if event.RecipientAddress == nil ||
			!common.IsHexAddress(*event.RecipientAddress) {
			return fmt.Errorf("valid recipient address is required")
		}

	default:
		return fmt.Errorf("unsupported outbox operation: %s", event.Operation)
	}

	if err := s.repo.Create(ctx, tx, event); err != nil {
		return fmt.Errorf("persist outbox event: %w", err)
	}

	return nil
}
