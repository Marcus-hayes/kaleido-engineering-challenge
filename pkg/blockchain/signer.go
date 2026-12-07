package blockchain

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type Signer struct {
	Auth *bind.TransactOpts
	Addr common.Address
}

func NewSigner(privateKeyHex string, chainID *big.Int) (*Signer, error) {
	if privateKeyHex == "" {
		return nil, fmt.Errorf("backend private key is required")
	}
	// Parse private key hex to key itself
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("parse backend private key: %w", err)
	}
	// Create signer
	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		return nil, fmt.Errorf("create transaction signer: %w", err)
	}
	// Ceiling for transaction gas
	auth.GasLimit = 0

	return &Signer{
		Auth: auth,
		Addr: crypto.PubkeyToAddress(privateKey.PublicKey),
	}, nil
}
