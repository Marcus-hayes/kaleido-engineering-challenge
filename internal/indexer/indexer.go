package indexer

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/config"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/contracts"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/rs/zerolog/log"
)

type Indexer struct {
	repo   Repository
	client ChainClient
	config config.BlockchainConfig

	auditABI abi.ABI
	nftABI   abi.ABI
}

func NewService(repo Repository, client ChainClient, cfg config.BlockchainConfig) (*Indexer, error) {
	auditABI, err := contracts.WorkOrderAuditMetaData.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("load audit contract ABI: %w", err)
	}

	nftABI, err := contracts.WorkOrderNFTMetaData.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("load NFT contract ABI: %w", err)
	}

	if cfg.BlockBatchSize == 0 {
		return nil, errors.New("indexer block batch size must be greater than zero")
	}

	return &Indexer{
		repo:     repo,
		client:   client,
		config:   cfg,
		auditABI: *auditABI,
		nftABI:   *nftABI,
	}, nil
}

func (s *Indexer) ValidateCheckpoint(ctx context.Context) error {
	checkpoint, err := s.repo.GetCheckpoint(ctx, s.config.ChainID)
	if err != nil {
		return fmt.Errorf("get checkpoint: %w", err)
	}

	if checkpoint == nil {
		return nil
	}

	currentHash, err := s.client.BlockHash(ctx, checkpoint.LastBlock)
	if err != nil {
		return fmt.Errorf("get checkpoint block hash: %w", err)
	}

	if checkpoint.LastBlockHash != nil &&
		!strings.EqualFold(currentHash, *checkpoint.LastBlockHash) {
		return fmt.Errorf(
			"checkpoint hash mismatch at block %d: stored %s, current %s",
			checkpoint.LastBlock,
			*checkpoint.LastBlockHash,
			currentHash,
		)
	}

	return nil
}

func (s *Indexer) Run(ctx context.Context) error {
	ticker := time.NewTicker(s.config.PollInterval)
	defer ticker.Stop()

	for {
		if err := s.Process(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			log.Error().
				Err(err).
				Msg("indexer processing failed")
		}

		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
		}
	}
}

func (s *Indexer) Process(ctx context.Context) error {
	checkpoint, err := s.repo.GetCheckpoint(ctx, s.config.ChainID)
	if err != nil {
		return fmt.Errorf("get checkpoint: %w", err)
	}

	var fromBlock uint64

	if checkpoint == nil {
		fromBlock = s.config.DeploymentBlock
	} else {
		if checkpoint.LastBlock == math.MaxUint64 {
			return errors.New("checkpoint block number overflow")
		}

		fromBlock = checkpoint.LastBlock + 1
	}

	currentBlock, err := s.client.CurrentBlock(ctx)
	if err != nil {
		return fmt.Errorf("get current block: %w", err)
	}

	// Don't process blocks that haven't reached confirmation depth
	if currentBlock < s.config.ConfirmationDepth {
		return nil
	}

	safeBlock := currentBlock - s.config.ConfirmationDepth

	if fromBlock > safeBlock {
		return nil
	}

	toBlock := safeBlock
	batchRange := s.config.BlockBatchSize - 1

	if batchRange < safeBlock-fromBlock {
		toBlock = fromBlock + batchRange
	}

	// Retrieve logs from both contracts.
	logs, err := s.contractLogs(ctx, fromBlock, toBlock)
	if err != nil {
		return fmt.Errorf("retrieve contract logs: %w", err)
	}

	events := make([]IndexedEvent, 0, len(logs))

	for _, chainLog := range logs {
		event, err := s.decodeLog(chainLog)
		if err != nil {
			return fmt.Errorf(
				"decode log at block %d, index %d: %w",
				chainLog.BlockNumber,
				chainLog.Index,
				err,
			)
		}

		events = append(events, event)
	}

	blockHash, err := s.client.BlockHash(ctx, toBlock)
	if err != nil {
		return fmt.Errorf("get ending block hash: %w", err)
	}

	nextCheckpoint := Checkpoint{
		ChainID:       s.config.ChainID,
		LastBlock:     toBlock,
		LastBlockHash: &blockHash,
	}

	if err := s.repo.SaveBatch(ctx, events, nextCheckpoint); err != nil {
		return fmt.Errorf("save indexed batch: %w", err)
	}

	log.Info().
		Uint64("from_block", fromBlock).
		Uint64("to_block", toBlock).
		Int("logs", len(logs)).
		Int("events", len(events)).
		Msg("indexed blockchain batch")

	return nil
}

func (s *Indexer) contractLogs(ctx context.Context, fromBlock uint64, toBlock uint64) ([]types.Log, error) {
	auditEvent, ok := s.auditABI.Events["WorkOrderEventRecorded"]
	if !ok {
		return nil, errors.New("WorkOrderEventRecorded missing from audit ABI")
	}

	nftMintEvent, ok := s.nftABI.Events["WorkOrderNFTMinted"]
	if !ok {
		return nil, errors.New("WorkOrderNFTMinted missing from NFT ABI")
	}

	transferEvent, ok := s.nftABI.Events["Transfer"]
	if !ok {
		return nil, errors.New("Transfer missing from NFT ABI")
	}

	query := ethereum.FilterQuery{
		FromBlock: new(big.Int).SetUint64(fromBlock),
		ToBlock:   new(big.Int).SetUint64(toBlock),
		Addresses: []common.Address{
			s.config.AuditContractAddr,
			s.config.NFTContractAddr,
		},
		Topics: [][]common.Hash{
			{
				auditEvent.ID,
				nftMintEvent.ID,
				transferEvent.ID,
			},
		},
	}

	logs, err := s.client.FilterLogs(ctx, query)
	if err != nil {
		return nil, err
	}

	// Preserve chain order
	sort.Slice(logs, func(a, b int) bool {
		if logs[a].BlockNumber != logs[b].BlockNumber {
			return logs[a].BlockNumber < logs[b].BlockNumber
		}

		return logs[a].Index < logs[b].Index
	})

	return logs, nil
}

func (s *Indexer) decodeLog(log types.Log) (IndexedEvent, error) {
	if len(log.Topics) == 0 {
		return IndexedEvent{}, errors.New("log has no topics")
	}

	switch log.Address {
	case s.config.AuditContractAddr:
		return s.decodeAuditLog(log)

	case s.config.NFTContractAddr:
		return s.decodeNFTLog(log)

	default:
		return IndexedEvent{}, fmt.Errorf(
			"unexpected contract address: %s",
			log.Address.Hex(),
		)
	}
}

func (s *Indexer) decodeAuditLog(log types.Log) (IndexedEvent, error) {
	eventABI, ok := s.auditABI.Events["WorkOrderEventRecorded"]
	if !ok {
		return IndexedEvent{}, errors.New("audit event missing from ABI")
	}

	if log.Topics[0] != eventABI.ID {
		return IndexedEvent{}, fmt.Errorf(
			"unexpected audit event signature: %s",
			log.Topics[0].Hex(),
		)
	}

	event, err := decodeWorkOrderEvent(eventABI, log)
	if err != nil {
		return IndexedEvent{}, err
	}

	event.ChainID = s.config.ChainID
	event.IndexedAt = time.Now().UTC()

	return IndexedEvent{
		Type:  IndexedEventAudit,
		Audit: event,
	}, nil
}

func (s *Indexer) decodeNFTLog(log types.Log) (IndexedEvent, error) {
	if len(log.Topics) == 0 {
		return IndexedEvent{}, errors.New("NFT log has no topics")
	}

	mintEvent, ok := s.nftABI.Events["WorkOrderNFTMinted"]
	if !ok {
		return IndexedEvent{}, errors.New("WorkOrderNFTMinted missing from NFT ABI")
	}

	transferEvent, ok := s.nftABI.Events["Transfer"]
	if !ok {
		return IndexedEvent{}, errors.New("Transfer missing from NFT ABI")
	}

	switch log.Topics[0] {
	case mintEvent.ID:
		return s.decodeNFTMintEvent(log)

	case transferEvent.ID:
		to := common.BytesToAddress(log.Topics[2].Bytes()[12:])
		if to == (common.Address{}) {
			return s.decodeNFTBurnEvent(log)
		}
		return s.decodeNFTTransferEvent(log)
	default:
		return IndexedEvent{}, fmt.Errorf(
			"unknown NFT event signature: %s",
			log.Topics[0].Hex(),
		)
	}
}

func (s *Indexer) decodeNFTMintEvent(log types.Log) (IndexedEvent, error) {
	if len(log.Topics) != 4 {
		return IndexedEvent{}, fmt.Errorf(
			"invalid WorkOrderNFTMinted topics: got %d, want 4",
			len(log.Topics),
		)
	}

	eventABI := s.nftABI.Events["WorkOrderNFTMinted"]
	if log.Topics[0] != eventABI.ID {
		return IndexedEvent{}, errors.New("unexpected WorkOrderNFTMinted signature")
	}

	var workOrderIDHash [32]byte
	copy(workOrderIDHash[:], log.Topics[1].Bytes())

	tokenID := new(big.Int).SetBytes(log.Topics[2].Bytes())
	to := common.BytesToAddress(log.Topics[3].Bytes()[12:])

	event := &NFTMintEvent{
		WorkOrderIDHash: workOrderIDHash,
		TokenID:         tokenID,
		To:              to,

		ChainID:     s.config.ChainID,
		TxHash:      log.TxHash,
		BlockNumber: log.BlockNumber,
		BlockHash:   log.BlockHash,
		LogIndex:    log.Index,

		IndexedAt: time.Now().UTC(),
	}

	return IndexedEvent{
		Type:      IndexedEventNFTMinted,
		NFTMinted: event,
	}, nil
}

func (s *Indexer) decodeNFTTransferEvent(log types.Log) (IndexedEvent, error) {
	if len(log.Topics) != 4 {
		return IndexedEvent{}, fmt.Errorf(
			"invalid Transfer topics: got %d, want 4",
			len(log.Topics),
		)
	}

	eventABI := s.nftABI.Events["Transfer"]
	if log.Topics[0] != eventABI.ID {
		return IndexedEvent{}, errors.New("unexpected Transfer signature")
	}

	from := common.BytesToAddress(log.Topics[1].Bytes()[12:])
	to := common.BytesToAddress(log.Topics[2].Bytes()[12:])
	tokenID := new(big.Int).SetBytes(log.Topics[3].Bytes())

	event := &NFTTransferEvent{
		From:    from,
		To:      to,
		TokenID: tokenID,

		ChainID:     s.config.ChainID,
		TxHash:      log.TxHash,
		BlockNumber: log.BlockNumber,
		BlockHash:   log.BlockHash,
		LogIndex:    log.Index,

		IndexedAt: time.Now().UTC(),
	}

	return IndexedEvent{
		Type:          IndexedEventNFTTransfered,
		NFTTransfered: event,
	}, nil
}

func (s *Indexer) decodeNFTBurnEvent(log types.Log) (IndexedEvent, error) {
	if len(log.Topics) != 4 {
		return IndexedEvent{}, fmt.Errorf(
			"invalid NFT burn Transfer topics: got %d, want 4",
			len(log.Topics),
		)
	}

	eventABI := s.nftABI.Events["Transfer"]
	if log.Topics[0] != eventABI.ID {
		return IndexedEvent{}, errors.New("unexpected NFT burn event signature")
	}

	from := common.BytesToAddress(log.Topics[1].Bytes()[12:])
	to := common.BytesToAddress(log.Topics[2].Bytes()[12:])
	tokenID := new(big.Int).SetBytes(log.Topics[3].Bytes())

	if from == (common.Address{}) {
		return IndexedEvent{}, errors.New("invalid NFT burn sender")
	}

	if to != (common.Address{}) {
		return IndexedEvent{}, errors.New("invalid NFT burn recipient")
	}

	if tokenID.Sign() <= 0 {
		return IndexedEvent{}, errors.New("invalid NFT burn token ID")
	}

	event := &NFTBurnEvent{
		From:        from,
		TokenID:     tokenID,
		ChainID:     s.config.ChainID,
		TxHash:      log.TxHash,
		BlockNumber: log.BlockNumber,
		BlockHash:   log.BlockHash,
		LogIndex:    log.Index,
		IndexedAt:   time.Now().UTC(),
	}

	return IndexedEvent{
		Type:      IndexedEventNFTBurned,
		NFTBurned: event,
	}, nil
}

func decodeWorkOrderEvent(eventABI abi.Event, log types.Log) (*WorkOrderEvent, error) {
	if len(log.Topics) == 0 || log.Topics[0] != eventABI.ID {
		return nil, errors.New("unexpected event signature")
	}

	indexedArgs := make(abi.Arguments, 0)
	nonIndexedArgs := eventABI.Inputs.NonIndexed()

	for _, arg := range eventABI.Inputs {
		if arg.Indexed {
			indexedArgs = append(indexedArgs, arg)
		}
	}

	if len(log.Topics) != len(indexedArgs)+1 {
		return nil, fmt.Errorf(
			"unexpected topic count: got %d, want %d",
			len(log.Topics),
			len(indexedArgs)+1,
		)
	}

	var indexedValues struct {
		EventId     [32]byte
		WorkOrderId [32]byte
		EventType   uint8
	}

	if err := abi.ParseTopics(
		&indexedValues,
		indexedArgs,
		log.Topics[1:],
	); err != nil {
		return nil, fmt.Errorf("decode indexed event arguments: %w", err)
	}

	values, err := nonIndexedArgs.Unpack(log.Data)
	if err != nil {
		return nil, fmt.Errorf("decode event data: %w", err)
	}

	if len(values) != 3 {
		return nil, fmt.Errorf(
			"unexpected event data argument count: got %d, want 3",
			len(values),
		)
	}

	actor, ok := values[0].(common.Address)
	if !ok {
		return nil, fmt.Errorf("invalid actor type: %T", values[0])
	}

	payloadHash, ok := values[1].([32]byte)
	if !ok {
		return nil, fmt.Errorf("invalid payload hash type: %T", values[1])
	}

	timestamp, ok := values[2].(*big.Int)
	if !ok || timestamp == nil || !timestamp.IsUint64() {
		return nil, errors.New("invalid event timestamp")
	}

	return &WorkOrderEvent{
		EventIDHash:     indexedValues.EventId,
		WorkOrderIDHash: indexedValues.WorkOrderId,
		EventType:       indexedValues.EventType,
		Actor:           actor.String(),
		PayloadHash:     payloadHash,
		Timestamp:       time.Unix(timestamp.Int64(), 0),

		TxHash:      log.TxHash.String(),
		BlockNumber: log.BlockNumber,
		BlockHash:   log.BlockHash,
		LogIndex:    log.Index,
	}, nil
}
