package blockchain

import "github.com/ethereum/go-ethereum/common"

type MintStatus string

const (
	MintStatusPending    MintStatus = "pending"
	MintStatusProcessing MintStatus = "processing"
	MintStatusSubmitted  MintStatus = "submitted"
	MintStatusConfirmed  MintStatus = "confirmed"
	MintStatusFailed     MintStatus = "failed"
)

type WorkOrderEvent struct {
	EventIDHash     [32]byte
	WorkOrderIDHash [32]byte
	EventType       uint8
	Actor           common.Address
	PayloadHash     [32]byte
	Timestamp       uint64

	TxHash      string
	BlockNumber uint64
	BlockHash   string
	LogIndex    uint
}
