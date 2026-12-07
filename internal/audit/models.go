package audit

import (
	"encoding/json"

	"github.com/google/uuid"
)

const (
	EventCreated uint8 = iota
	EventUpdated
	EventInReview
	EventAssigned
	EventStarted
	EventCompleted
	EventClosed
	EventReopened
)

type Event struct {
	ID          uuid.UUID       `json:"id"`
	WorkOrderID uuid.UUID       `json:"work_order_id"`
	ActorID     *uuid.UUID      `json:"actor_id,omitempty"`
	EventType   string          `json:"event_type"`
	FromStatus  *string         `json:"from_status,omitempty"`
	ToStatus    *string         `json:"to_status,omitempty"`
	Details     json.RawMessage `json:"details"`
}

type BlockchainPayload struct {
	EventID           uuid.UUID
	WorkOrderID       uuid.UUID
	EventType         string
	ContractEventType uint8
	PayloadHash       []byte
}
