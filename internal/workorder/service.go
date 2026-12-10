package workorder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/audit"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/outbox"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/user"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidInput         = errors.New("invalid work order input")
	ErrWorkOrderNotEditable = errors.New("work order is not editable")
)

type Service struct {
	db        *pgxpool.Pool
	repo      Repository
	userRepo  user.Repository
	auditSvc  *audit.Service
	outboxSvc *outbox.Service
}

func NewService(
	db *pgxpool.Pool,
	repo Repository,
	userRepo user.Repository,
	auditSvc *audit.Service,
	outboxSvc *outbox.Service,
) *Service {
	return &Service{
		db:        db,
		repo:      repo,
		userRepo:  userRepo,
		auditSvc:  auditSvc,
		outboxSvc: outboxSvc,
	}
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (*WorkOrder, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]WorkOrder, error) {
	return s.repo.List(ctx)
}

func (s *Service) Create(ctx context.Context, input CreateRequest) (*WorkOrder, error) {
	order := &WorkOrder{
		ID:              uuid.New(),
		PropertyAddress: input.PropertyAddress,
		Title:           strings.TrimSpace(input.Title),
		Description:     strings.TrimSpace(input.Description),
		Category:        input.Category,
		Priority:        input.Priority,
		Status:          StatusSubmitted,
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin create work order: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := s.repo.Create(ctx, tx, order); err != nil {
		return nil, err
	}

	orderBytes, err := json.Marshal(order)
	if err != nil {
		return nil, fmt.Errorf("error encoding order to JSON: %w", err)
	}
	event := audit.Event{
		ID:          uuid.New(),
		WorkOrderID: order.ID,
		EventType:   "created",
		FromStatus:  nil,
		ToStatus:    (*string)(&order.Status),
		Details:     orderBytes,
	}

	// TODO: We don't need the audit event to generate this payload. Move from audit to outbox
	_, blockchainPayload, err := s.auditSvc.CreateEvent(ctx, tx, event)
	if err != nil {
		return nil, fmt.Errorf("create create audit event: %w", err)
	}

	// Mint NFT event
	nftOutboxPayload := outbox.Input{
		Operation:         outbox.OutboxOperationNFTMint,
		EventID:           uuid.New(),
		WorkOrderID:       blockchainPayload.WorkOrderID,
		EventType:         blockchainPayload.EventType,
		ContractEventType: blockchainPayload.ContractEventType,
		PayloadHash:       blockchainPayload.PayloadHash,
	}

	if err := s.outboxSvc.CreateEvent(ctx, tx, nftOutboxPayload); err != nil {
		return nil, fmt.Errorf("create NFT mint outbox event: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit create work order: %w", err)
	}

	return order, nil
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, input UpdateRequest) (*WorkOrder, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin update work order: %w", err)
	}
	defer tx.Rollback(ctx)

	order, err := s.repo.GetForUpdate(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	if input.Title != nil {
		order.Title = *input.Title
	}

	if input.Description != nil {
		order.Description = *input.Description
	}

	if input.Category != nil {
		order.Category = *input.Category
	}

	if input.Priority != nil {
		order.Priority = *input.Priority
	}

	// Store original status
	fromStatus := order.Status
	toStatus := order.Status

	// Validate status values
	if input.Status != nil {
		if !CanTransitionStatus(fromStatus, *input.Status) {
			return nil, fmt.Errorf("invalid status transition")
		}
		if *input.Status == StatusAssigned {
			return nil, fmt.Errorf("must designate assignee_id for this status transition")
		}
		// Update work order with new status
		order.Status = *input.Status
		toStatus = *input.Status
	}

	// Capture original assignee before applying updates
	fromAssigneeID := order.AssigneeID

	var recipientAddress *string
	assigneeChanged := false

	if input.AssigneeID != nil {
		if input.Status != nil {
			return nil, fmt.Errorf("invalid payload: status and assignee updates are mutually-exclusive")
		}
		// Validate the requested assignee exists
		user, err := s.userRepo.Get(ctx, tx, *input.AssigneeID)
		if err != nil {
			return nil, fmt.Errorf("get assignee: %w", err)
		}

		// Only initiate a transfer if the assignee actually changed
		if fromAssigneeID == nil || *fromAssigneeID != user.ID {
			assigneeChanged = true

			address := user.WalletAddress
			recipientAddress = address
		}

		order.Status = StatusAssigned
		toStatus = StatusAssigned

		if !CanTransitionStatus(fromStatus, toStatus) {
			return nil, fmt.Errorf("invalid status transition")
		}

		order.AssigneeID = &user.ID
	}

	shouldBurnNFT := fromStatus != StatusClosed && toStatus == StatusClosed

	if err := s.repo.Update(ctx, tx, order); err != nil {
		return nil, fmt.Errorf("update work order: %w", err)
	}

	// Determine audit event type using actual status transition.
	eventType := "updated"

	if fromStatus != toStatus {
		eventType = determineAuditEventType(toStatus)
	}

	inputBytes, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}

	event := audit.Event{
		WorkOrderID: order.ID,
		EventType:   eventType,
		FromStatus:  (*string)(&fromStatus),
		ToStatus:    (*string)(&toStatus),
		Details:     json.RawMessage(inputBytes),
	}

	// TODO: blockchain payload generation should be in outbox service
	_, blockchainPayload, err := s.auditSvc.CreateEvent(ctx, tx, event)
	if err != nil {
		return nil, fmt.Errorf("create update audit event: %w", err)
	}

	nftOutboxPayload := outbox.Input{
		TokenID:           order.TokenID,
		EventID:           uuid.New(),
		WorkOrderID:       blockchainPayload.WorkOrderID,
		EventType:         blockchainPayload.EventType,
		ContractEventType: blockchainPayload.ContractEventType,
		PayloadHash:       blockchainPayload.PayloadHash,
		RecipientAddress:  recipientAddress,
	}

	if assigneeChanged {
		nftOutboxPayload.Operation = outbox.OutboxOperationNFTTransfer
		if err := s.outboxSvc.CreateEvent(ctx, tx, nftOutboxPayload); err != nil {
			return nil, fmt.Errorf("create NFT outbox event: %w", err)
		}
	} else if shouldBurnNFT {
		nftOutboxPayload.Operation = outbox.OutboxOperationNFTBurn
		if err := s.outboxSvc.CreateEvent(ctx, tx, nftOutboxPayload); err != nil {
			return nil, fmt.Errorf("create NFT outbox event: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit update work order: %w", err)
	}

	return order, nil
}

func CanTransitionStatus(from string, to string) bool {
	transitions := map[string][]string{
		StatusSubmitted: {
			StatusInReview,
			StatusClosed,
		},
		StatusInReview: {
			StatusAssigned,
			StatusClosed,
		},
		StatusAssigned: {
			StatusAssigned,
			StatusInProgress,
			StatusClosed,
		},
		StatusInProgress: {
			StatusCompleted,
			StatusClosed,
		},
		StatusCompleted: {
			StatusClosed,
			StatusReopened,
		},
		StatusReopened: {
			StatusInReview,
			StatusClosed,
		},
	}
	fmt.Println(from)
	fmt.Println(slices.Contains(transitions[from], to))
	return slices.Contains(transitions[from], to)
}

func determineAuditEventType(newStatus string) string {
	switch newStatus {
	case StatusAssigned:
		return "assigned"

	case StatusInProgress:
		return "started"

	case StatusInReview:
		return "in_review"

	case StatusCompleted:
		return "completed"

	case StatusReopened:
		return "reopened"

	case StatusClosed:
		return "closed"
	}
	return "updated"
}
