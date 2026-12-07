package pkg

import (
	"github.com/google/uuid"

	"github.com/ethereum/go-ethereum/crypto"
)

func UUIDToBytes32(id uuid.UUID) [32]byte {
	return crypto.Keccak256Hash(id[:])
}
