package workorder

import (
	"math/big"
	"slices"
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusSubmitted  Status = "submitted"
	StatusInReview   Status = "in_review"
	StatusAssigned   Status = "assigned"
	StatusInProgress Status = "in_progress"
	StatusCompleted  Status = "completed"
	StatusClosed     Status = "closed"
	StatusReopened   Status = "reopened"
)

func (s Status) IsValid() bool {
	switch s {
	case StatusSubmitted,
		StatusInReview,
		StatusAssigned,
		StatusInProgress,
		StatusCompleted,
		StatusClosed,
		StatusReopened:
		return true
	default:
		return false
	}
}

func (s Status) CanTransition(to Status) bool {
	transitions := map[Status][]Status{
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

	return slices.Contains(transitions[s], to)
}

type Category string

const (
	CategoryHVAC       Category = "hvac"
	CategoryPlumbing   Category = "plumbing"
	CategoryElectrical Category = "electrical"
	CategoryRoofing    Category = "roofing"
	CategoryAppliance  Category = "appliance"
	CategoryGeneral    Category = "general"
)

func (c Category) IsValid() bool {
	switch c {
	case CategoryHVAC,
		CategoryPlumbing,
		CategoryElectrical,
		CategoryRoofing,
		CategoryAppliance,
		CategoryGeneral:
		return true
	default:
		return false
	}
}

type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityNormal Priority = "normal"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

func (p Priority) IsValid() bool {
	switch p {
	case PriorityLow,
		PriorityNormal,
		PriorityHigh,
		PriorityUrgent:
		return true
	default:
		return false
	}
}

type WorkOrder struct {
	ID              uuid.UUID  `json:"id"`
	PropertyAddress string     `json:"property_address"`
	AssigneeID      *uuid.UUID `json:"assignee_id,omitempty"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	Category        Category   `json:"category"`
	Priority        Priority   `json:"priority"`
	Status          Status     `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	TokenID         *big.Int   `json:"token_id"`
}

type CreateRequest struct {
	PropertyAddress string `json:"property_address" binding:"required"`
	Title           string `json:"title" binding:"required"`
	Description     string `json:"description" binding:"required"`

	Category string `json:"category" binding:"required" enums:"plumbing,electrical,hvac,appliance,general"`
	Priority string `json:"priority" binding:"required" enums:"low,medium,high,urgent"`
}

type UpdateRequest struct {
	Title       string    `json:"title" binding:"min=3,max=255"`
	Description string    `json:"description"`
	Category    *Category `json:"category" enums:"plumbing,electrical,hvac,appliance,general"`
	Priority    *Priority `json:"priority" enums:"low,medium,high,urgent"`
	Status      *Status   `json:"status" enums:"open,in_review,assigned,in_progress,completed,reopened,closed"`
	AssigneeID  *string   `json:"assignee_id"`
}

type CreateInput struct {
	PropertyAddress string
	Title           string
	Description     string
	Category        Category
	Priority        Priority
}

type UpdateInput struct {
	Title       *string    `json:"title,omitempty"`
	Description *string    `json:"description,omitempty"`
	Status      *Status    `json:"status,omitempty"`
	Category    *Category  `json:"category,omitempty"`
	Priority    *Priority  `json:"priority,omitempty"`
	AssigneeID  *uuid.UUID `json:"assignee_id,omitempty"`
}

type Response struct {
	ID              string    `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	PropertyAddress string    `json:"property_address"`
	Title           string    `json:"title"`
	Description     *string   `json:"description,omitempty"`
	Category        string    `json:"category" example:"plumbing"`
	Priority        string    `json:"priority" example:"high"`
	Status          string    `json:"status" example:"submitted"`
	AssigneeID      *string   `json:"assignee_id,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (order WorkOrder) ToResponse() Response {
	var assigneeID string
	if order.AssigneeID != nil {
		assigneeID = order.AssigneeID.String()
	}
	response := Response{
		ID:              order.ID.String(),
		PropertyAddress: order.PropertyAddress,
		Title:           order.Title,
		Description:     &order.Description,
		AssigneeID:      &assigneeID,
		Category:        string(order.Category),
		Priority:        string(order.Priority),
		Status:          string(order.Status),
		CreatedAt:       order.CreatedAt,
		UpdatedAt:       order.UpdatedAt,
	}
	return response
}

type ListResponse struct {
	Results []Response `json:"results"`
}
