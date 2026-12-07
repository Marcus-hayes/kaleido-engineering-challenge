package indexer

import (
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

type IndexedEventType string

const (
	IndexedEventAudit         IndexedEventType = "audited"
	IndexedEventNFTMinted     IndexedEventType = "minted"
	IndexedEventNFTTransfered IndexedEventType = "transferred"
	IndexedEventNFTBurned     IndexedEventType = "burned"
)

type IndexedEvent struct {
	Type IndexedEventType

	Audit         *WorkOrderEvent
	NFTMinted     *NFTMintEvent
	NFTTransfered *NFTTransferEvent
	NFTBurned     *NFTBurnEvent
}

type WorkOrderEvent struct {
	EventIDHash     [32]byte
	WorkOrderIDHash [32]byte
	EventType       uint8
	Actor           string
	PayloadHash     [32]byte
	Timestamp       time.Time
	ChainID         int64
	TxHash          string
	BlockNumber     uint64
	BlockHash       common.Hash
	LogIndex        uint
	IndexedAt       time.Time
}

type NFTMintEvent struct {
	WorkOrderIDHash [32]byte
	TokenID         *big.Int
	To              common.Address
	ChainID         int64
	TxHash          common.Hash
	BlockNumber     uint64
	BlockHash       common.Hash
	LogIndex        uint
	IndexedAt       time.Time
}

type NFTTransferEvent struct {
	WorkOrderIDHash [32]byte
	From            common.Address
	To              common.Address
	TokenID         *big.Int
	ChainID         int64
	TxHash          common.Hash
	BlockNumber     uint64
	BlockHash       common.Hash
	LogIndex        uint
	IndexedAt       time.Time
}

type NFTBurnEvent struct {
	WorkOrderIDHash [32]byte
	ChainID         int64
	TokenID         *big.Int
	From            common.Address
	TxHash          common.Hash
	BlockNumber     uint64
	BlockHash       common.Hash
	LogIndex        uint
	IndexedAt       time.Time
}

type Checkpoint struct {
	ChainID       int64
	LastBlock     uint64
	LastBlockHash *string
}
