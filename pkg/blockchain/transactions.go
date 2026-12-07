package blockchain

import (
	"context"
	"fmt"

	"github.com/Marcus-hayes/kaleido-engineering-challenge/pkg"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/pkg/contracts"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/google/uuid"
)

// type Transaction interface {
// 	RecordWorkOrderEvent(ctx context.Context, eventID uuid.UUID, workOrderID uuid.UUID, eventType string, payloadHash []byte) (string, error)
// 	Submit(ctx context.Context, send func(*bind.TransactOpts) (*types.Transaction, error)) (*types.Receipt, error)
// }

// iota is used in const declarations to simplify definitions of incrementing numbersl; zero-indexed
type EventType uint8

const (
	EventCreated EventType = iota
	EventInReview
	EventUpdated
	EventAssigned
	EventStarted
	EventCompleted
	EventReopened
	EventClosed
)

type TransactionService struct {
	AuditContract *contracts.WorkOrderAudit
	NFTContract   *contracts.WorkOrderNFT
	Client        *Client
	Signer        *Signer
}

func NewTransactionService(client *Client, signer *Signer) (*TransactionService, error) {
	if client == nil || signer == nil {
		return nil, fmt.Errorf("blockchain client and signer are required")
	}

	auditContract, err := contracts.NewWorkOrderAudit(
		client.AuditContractAddr,
		client.RPC,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize audit contract: %w", err)
	}
	nftContract, err := contracts.NewWorkOrderNFT(
		client.NFTContractAddress,
		client.RPC,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize nft contract: %w", err)
	}
	return &TransactionService{
		NFTContract:   nftContract,
		AuditContract: auditContract,
		Client:        client,
		Signer:        signer,
	}, nil
}

func (s *TransactionService) Submit(ctx context.Context, send func(*bind.TransactOpts) (*types.Transaction, error)) (*types.Transaction, error) {
	if s.Client == nil || s.Signer == nil {
		return nil, fmt.Errorf("blockchain client and signer are required")
	}

	auth := *s.Signer.Auth
	auth.Context = ctx
	tx, err := send(&auth)
	if err != nil {
		return nil, fmt.Errorf("submit blockchain transaction: %w", err)
	}
	return tx, nil
}

func (s *TransactionService) WaitForReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	return s.Client.waitForReceipt(ctx, txHash)
}

func (s *TransactionService) RecordWorkOrderEvent(ctx context.Context, eventID uuid.UUID, workOrderID uuid.UUID, eventType string, payloadHash []byte) (string, error) {
	if eventID == uuid.Nil {
		return "", fmt.Errorf("event ID cannot be empty")
	}

	if workOrderID == uuid.Nil {
		return "", fmt.Errorf("work order ID cannot be empty")
	}

	// Convert application event string to contract enum.
	contractEventType, err := ParseEventType(eventType)
	if err != nil {
		return "", err
	}

	// Solidity expects bytes32.
	if len(payloadHash) != 32 {
		return "", fmt.Errorf(
			"payload hash must be 32 bytes, got %d",
			len(payloadHash),
		)
	}

	var hash [32]byte
	copy(hash[:], payloadHash)

	eventIDHash := pkg.UUIDToBytes32(eventID)
	workOrderIDHash := pkg.UUIDToBytes32(workOrderID)

	tx, err := s.Submit(
		ctx,
		func(opts *bind.TransactOpts) (*types.Transaction, error) {
			return s.AuditContract.RecordWorkOrderEvent(
				opts,
				eventIDHash,
				workOrderIDHash,
				uint8(contractEventType),
				hash,
			)
		},
	)

	return tx.Hash().Hex(), nil
}

func ParseEventType(eventType string) (EventType, error) {
	switch eventType {
	case "work_order.created":
		return EventCreated, nil

	case "work_order.in_review":
		return EventInReview, nil

	case "work_order.updated":
		return EventUpdated, nil

	case "work_order.assigned":
		return EventAssigned, nil

	case "work_order.started":
		return EventStarted, nil

	case "work_order.completed":
		return EventCompleted, nil

	case "work_order.reopened":
		return EventReopened, nil

	case "work_order.closed":
		return EventClosed, nil

	default:
		return 0, fmt.Errorf(
			"unsupported event type: %s",
			eventType,
		)
	}
}
