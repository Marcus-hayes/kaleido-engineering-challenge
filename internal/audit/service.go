package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Marcus-hayes/kaleido-engineering-challenge/pkg/blockchain"
	"github.com/ethereum/go-ethereum/crypto"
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

func (s *Service) CreateEvent(ctx context.Context, tx pgx.Tx, event Event) (*Event, *BlockchainPayload, error) {
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}

	if event.WorkOrderID == uuid.Nil {
		return nil, nil, errors.New("work order ID is required")
	}

	if event.EventType == "" {
		return nil, nil, errors.New("event type is required")
	}

	if !json.Valid(event.Details) {
		return nil, nil, errors.New("event details must be valid JSON")
	}

	contractEventType, err := blockchain.ParseEventType(event.EventType)
	if err != nil {
		return nil, nil, err
	}

	hashInput, err := json.Marshal(event)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal audit event: %w", err)
	}

	payloadHash := crypto.Keccak256Hash(hashInput)

	if err := s.repo.CreateEvent(ctx, tx, event); err != nil {
		return nil, nil, fmt.Errorf("persist audit event: %w", err)
	}

	payload := BlockchainPayload{
		EventID:           event.ID,
		WorkOrderID:       event.WorkOrderID,
		EventType:         event.EventType,
		ContractEventType: uint8(contractEventType),
		PayloadHash:       payloadHash.Bytes(),
	}

	return &event, &payload, nil
}
