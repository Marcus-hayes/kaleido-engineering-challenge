package blockchain

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/config"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type Client struct {
	RPC                *ethclient.Client
	ChainID            *big.Int
	AuditContractAddr  common.Address
	NFTContractAddress common.Address
}

func NewClient(ctx context.Context, cfg config.BlockchainConfig) (*Client, error) {
	// Input Validations
	if !common.IsHexAddress(cfg.AuditContractAddr.String()) {
		return nil, fmt.Errorf("invalid contract address")
	}
	// Connect
	rpc, err := ethclient.DialContext(ctx, cfg.RPCURL)
	if err != nil {
		return nil, fmt.Errorf("failed Besu connection: %w", err)
	}
	// Chain & Contract Validations
	expectedChainID := big.NewInt(cfg.ChainID)
	actualChainID, err := rpc.ChainID(ctx)
	if err != nil {
		rpc.Close()
		return nil, fmt.Errorf("read Besu chain ID: %w", err)
	}
	if actualChainID.Cmp(expectedChainID) != 0 {
		rpc.Close()
		return nil, fmt.Errorf(
			"unexpected chain ID: expected %s, got %s", expectedChainID, actualChainID)
	}
	auditCode, err := rpc.CodeAt(ctx, cfg.AuditContractAddr, nil)
	if err != nil {
		rpc.Close()
		return nil, fmt.Errorf("read contract bytecode: %w", err)
	}
	if len(auditCode) == 0 {
		rpc.Close()
		return nil, fmt.Errorf("no contract bytecode found at %s", cfg.AuditContractAddr.Hex())
	}
	nftCode, err := rpc.CodeAt(ctx, cfg.NFTContractAddr, nil)
	if err != nil {
		rpc.Close()
		return nil, fmt.Errorf("read contract bytecode: %w", err)
	}
	if len(nftCode) == 0 {
		rpc.Close()
		return nil, fmt.Errorf("no contract bytecode found at %s", cfg.NFTContractAddr.Hex())
	}

	return &Client{
		RPC:                rpc,
		ChainID:            actualChainID,
		AuditContractAddr:  cfg.AuditContractAddr,
		NFTContractAddress: cfg.NFTContractAddr,
	}, nil
}

func (c *Client) Close() {
	if c != nil && c.RPC != nil {
		c.RPC.Close()
	}
}

func (c *Client) waitForReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		receipt, err := c.RPC.TransactionReceipt(ctx, txHash)
		if err == nil {
			if receipt.Status != types.ReceiptStatusSuccessful {
				return receipt, fmt.Errorf(
					"transaction reverted: %s",
					txHash.Hex(),
				)
			}
			return receipt, nil
		}

		if !errors.Is(err, ethereum.NotFound) {
			return nil, fmt.Errorf(
				"retrieve transaction receipt: %w",
				err,
			)
		}

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf(
				"waiting for transaction %s: %w",
				txHash.Hex(),
				ctx.Err(),
			)
		case <-ticker.C:
		}
	}
}
