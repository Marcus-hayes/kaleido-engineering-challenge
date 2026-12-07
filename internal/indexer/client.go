package indexer

import (
	"context"
	"fmt"
	"math/big"

	"github.com/Marcus-hayes/kaleido-engineering-challenge/pkg/blockchain"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
)

type ChainClient interface {
	CurrentBlock(ctx context.Context) (uint64, error)
	FilterLogs(ctx context.Context, query ethereum.FilterQuery) ([]types.Log, error)
	BlockHash(ctx context.Context, blockNumber uint64) (string, error)
}

type RPCClient struct {
	client *blockchain.Client
}

func NewClient(client *blockchain.Client) *RPCClient {
	return &RPCClient{
		client: client,
	}
}

func (c *RPCClient) CurrentBlock(ctx context.Context) (uint64, error) {
	block, err := c.client.RPC.BlockNumber(ctx)
	if err != nil {
		return 0, fmt.Errorf("get current block: %w", err)
	}

	return block, nil
}

func (c *RPCClient) FilterLogs(ctx context.Context, query ethereum.FilterQuery) ([]types.Log, error) {
	logs, err := c.client.RPC.FilterLogs(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("filter contract logs: %w", err)
	}

	return logs, nil
}

func (c *RPCClient) BlockHash(ctx context.Context, blockNumber uint64) (string, error) {
	block, err := c.client.RPC.BlockByNumber(
		ctx,
		new(big.Int).SetUint64(blockNumber),
	)
	if err != nil {
		return "", fmt.Errorf("get block %d: %w", blockNumber, err)
	}

	return block.Hash().Hex(), nil
}
