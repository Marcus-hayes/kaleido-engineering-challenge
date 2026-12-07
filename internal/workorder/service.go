package workorder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/audit"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/outbox"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/user"
	"github.com/jackc/pgx/v5"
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

func (s *Service) Create(ctx context.Context, input CreateInput) (*WorkOrder, error) {
	input.Category = Category(
		strings.ToLower(strings.TrimSpace(string(input.Category))),
	)

	input.Priority = Priority(
		strings.ToLower(strings.TrimSpace(string(input.Priority))),
	)

	if !input.Category.IsValid() || !input.Priority.IsValid() || strings.TrimSpace(input.Title) == "" {
		return nil, ErrInvalidInput
	}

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
		EventType:   "work_order.created",
		FromStatus:  nil,
		ToStatus:    (*string)(&order.Status),
		Details:     orderBytes,
	}

	blockChainPayload, err := s.recordEvent(ctx, tx, event)
	if err != nil {
		return nil, err
	}
	// Mint NFT event
	nftOutboxPayload := outbox.Input{
		Operation:         outbox.OutboxOperationNFTMint,
		EventID:           uuid.New(),
		WorkOrderID:       blockChainPayload.WorkOrderID,
		EventType:         blockChainPayload.EventType,
		ContractEventType: blockChainPayload.ContractEventType,
		PayloadHash:       blockChainPayload.PayloadHash,
	}

	if err := s.outboxSvc.CreateEvent(ctx, tx, nftOutboxPayload); err != nil {
		return nil, fmt.Errorf("create NFT mint outbox event: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit create work order: %w", err)
	}

	return order, nil
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, input UpdateInput) (*WorkOrder, error) {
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
		title := strings.TrimSpace(*input.Title)
		if title == "" {
			return nil, fmt.Errorf("%w: title cannot be empty", ErrInvalidInput)
		}
		if len(title) > 255 {
			return nil, fmt.Errorf("%w: title cannot exceed 255 characters", ErrInvalidInput)
		}
		order.Title = title
	}

	if input.Description != nil {
		description := strings.TrimSpace(*input.Description)
		if len(description) > 5000 {
			return nil, fmt.Errorf("%w: description cannot exceed 5000 characters", ErrInvalidInput)
		}
		order.Description = description
	}

	if input.Category != nil {
		if !input.Category.IsValid() {
			return nil, fmt.Errorf("%w: unsupported category", ErrInvalidInput)
		}
		order.Category = *input.Category
	}

	if input.Priority != nil {
		if !input.Priority.IsValid() {
			return nil, fmt.Errorf("%w: unsupported priority", ErrInvalidInput)
		}
		order.Priority = *input.Priority
	}

	// Store original status
	fromStatus := order.Status
	toStatus := order.Status

	// Validate status values
	if input.Status != nil {
		if !input.Status.IsValid() {
			return nil, fmt.Errorf("%w: unsupported status", ErrInvalidInput)
		}

		if !fromStatus.CanTransition(*input.Status) {
			return nil, fmt.Errorf("invalid status transition")
		}
		if *input.Status == StatusAssigned && input.AssigneeID == nil {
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
			return nil, fmt.Errorf("invalid payload: status and assignee updates are mutually-exclu")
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

		if !fromStatus.CanTransition(toStatus) {
			return nil, fmt.Errorf("invalid status transition")
		}

		order.AssigneeID = &user.ID
	}

	shouldBurnNFT := fromStatus != StatusClosed && toStatus == StatusClosed

	if err := s.repo.Update(ctx, tx, order); err != nil {
		return nil, fmt.Errorf("update work order: %w", err)
	}

	// Determine audit event type using actual status transition.
	eventType := "work_order.updated"

	if fromStatus != toStatus {
		eventType = determineAuditEventType(fromStatus, toStatus)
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

	blockchainPayload, err := s.recordEvent(ctx, tx, event)
	if err != nil {
		return nil, err
	}

	if assigneeChanged {
		nftOutboxPayload := outbox.Input{
			TokenID:           order.TokenID,
			Operation:         outbox.OutboxOperationNFTTransfer,
			EventID:           uuid.New(),
			WorkOrderID:       blockchainPayload.WorkOrderID,
			EventType:         blockchainPayload.EventType,
			ContractEventType: blockchainPayload.ContractEventType,
			PayloadHash:       blockchainPayload.PayloadHash,
			RecipientAddress:  recipientAddress,
		}
		if err := s.outboxSvc.CreateEvent(ctx, tx, nftOutboxPayload); err != nil {
			return nil, fmt.Errorf("create NFT transfer event: %w", err)
		}
	} else if shouldBurnNFT {
		nftOutboxPayload := outbox.Input{
			TokenID:           order.TokenID,
			Operation:         outbox.OutboxOperationNFTBurn,
			EventID:           uuid.New(),
			WorkOrderID:       blockchainPayload.WorkOrderID,
			EventType:         blockchainPayload.EventType,
			ContractEventType: blockchainPayload.ContractEventType,
			PayloadHash:       blockchainPayload.PayloadHash,
		}
		if err := s.outboxSvc.CreateEvent(ctx, tx, nftOutboxPayload); err != nil {
			return nil, fmt.Errorf("create NFT burn event: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit update work order: %w", err)
	}

	return order, nil
}

func (s *Service) recordEvent(ctx context.Context, tx pgx.Tx, event audit.Event) (*audit.BlockchainPayload, error) {
	_, payload, err := s.auditSvc.CreateEvent(ctx, tx, event)
	if err != nil {
		return nil, fmt.Errorf("create audit event: %w", err)
	}

	outboxInput := outbox.Input{
		Operation:         outbox.OutboxOperationAudit,
		EventID:           payload.EventID,
		WorkOrderID:       payload.WorkOrderID,
		EventType:         payload.EventType,
		ContractEventType: payload.ContractEventType,
		PayloadHash:       payload.PayloadHash,
	}

	if err := s.outboxSvc.CreateEvent(ctx, tx, outboxInput); err != nil {
		return nil, fmt.Errorf("create outbox event: %w", err)
	}

	return payload, nil
}

func determineAuditEventType(previousStatus, newStatus Status) string {
	switch newStatus {
	case StatusAssigned:
		if previousStatus != StatusAssigned {
			return "work_order.assigned"
		}

	case StatusInProgress:
		return "work_order.started"

	case StatusInReview:
		return "work_order.in_review"

	case StatusCompleted:
		return "work_order.completed"

	case StatusReopened:
		return "work_order.reopened"

	case StatusClosed:
		return "work_order.closed"
	}

	return "work_order.updated"
}
