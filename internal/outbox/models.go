package outbox

import (
	"math/big"
	"time"

	"github.com/google/uuid"
)

type OutboxOperation string

const (
	OutboxOperationAudit       OutboxOperation = "audit"
	OutboxOperationNFTMint     OutboxOperation = "nft_mint"
	OutboxOperationNFTTransfer OutboxOperation = "nft_transfer"
	OutboxOperationNFTBurn     OutboxOperation = "nft_burn"
)

type Event struct {
	ID              uuid.UUID
	Operation       OutboxOperation
	WorkOrderID     uuid.UUID
	WorkOrderIDHash []byte
	// Audit-specific
	EventID           uuid.UUID
	EventIDHash       []byte
	EventType         string
	ContractEventType uint8
	PayloadHash       []byte
	// NFT-specific
	TokenID          *big.Int
	RecipientAddress *string
	// Transaction-specific
	Status        string
	TxHash        *string
	Attempts      int
	NextAttemptAt time.Time
	LockedAt      *time.Time
	LastError     *string
	CreatedAt     time.Time
	SubmittedAt   *time.Time
	ConfirmedAt   *time.Time
}

type Input struct {
	TokenID           *big.Int
	EventID           uuid.UUID
	WorkOrderID       uuid.UUID
	EventType         string
	ContractEventType uint8
	PayloadHash       []byte
	Operation         OutboxOperation
	RecipientAddress  *string
}

type TransferInput struct {
	WorkOrderID      uuid.UUID
	RecipientAddress string
}
