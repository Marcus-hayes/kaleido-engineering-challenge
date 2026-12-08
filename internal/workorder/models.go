package workorder

import (
	"math/big"
	"time"

	"github.com/google/uuid"
)

const (
	StatusSubmitted  string = "submitted"
	StatusInReview   string = "in_review"
	StatusAssigned   string = "assigned"
	StatusInProgress string = "in_progress"
	StatusCompleted  string = "completed"
	StatusClosed     string = "closed"
	StatusReopened   string = "reopened"
)

type WorkOrder struct {
	ID              uuid.UUID  `json:"id"`
	PropertyAddress string     `json:"property_address"`
	AssigneeID      *uuid.UUID `json:"assignee_id,omitempty"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	Category        string     `json:"category"`
	Priority        string     `json:"priority"`
	Status          string     `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	TokenID         *big.Int   `json:"token_id"`
}

type CreateRequest struct {
	PropertyAddress string `json:"property_address" binding:"required"`
	Title           string `json:"title" binding:"required,min=3,max=50"`
	Description     string `json:"description" binding:"required"`
	Category        string `json:"category" binding:"required,oneof=plumbing electrical hvac appliance general"`
	Priority        string `json:"priority" binding:"required,oneof=low medium high urgent"`
}

type UpdateRequest struct {
	Title       *string    `json:"title,omitempty" binding:"omitnil,min=3,max=50"`
	Description *string    `json:"description,omitempty"`
	Category    *string    `json:"category,omitempty" binding:"omitnil,oneof=plumbing electrical hvac appliance general"`
	Priority    *string    `json:"priority,omitempty" binding:"omitnil,oneof=low medium high urgent"`
	Status      *string    `json:"status,omitempty" binding:"omitnil,oneof=submitted in_review in_progress completed reopened closed"`
	AssigneeID  *uuid.UUID `json:"assignee_id,omitempty" binding:"omitnil,uuid"`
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
