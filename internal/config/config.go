package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	Blockchain BlockchainConfig
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	URL string
}

type BlockchainConfig struct {
	RPCURL            string
	ChainID           int64
	AuditContractAddr common.Address
	NFTContractAddr   common.Address
	PrivateKey        string
	DeploymentBlock   uint64
	PollInterval      time.Duration
	BlockBatchSize    uint64
	ConfirmationDepth uint64
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Database: DatabaseConfig{
			URL: os.Getenv("DATABASE_URL"),
		},
		Blockchain: BlockchainConfig{
			RPCURL:            os.Getenv("BESU_RPC_URL"),
			AuditContractAddr: common.HexToAddress(os.Getenv("AUDIT_CONTRACT_ADDR")),
			NFTContractAddr:   common.HexToAddress(os.Getenv("NFT_CONTRACT_ADDR")),
			PrivateKey:        os.Getenv("OUTBOX_PRIVATE_KEY"),
			// DeploymentBlock: ,
			PollInterval:      3 * time.Second,
			BlockBatchSize:    100,
			ConfirmationDepth: 0,
		},
	}
	chainID, err := strconv.ParseInt(
		getEnv("CHAIN_ID", "1337"), 10, 64,
	)
	if err != nil || chainID <= 0 {
		return nil, fmt.Errorf("invalid CHAIN_ID")
	}
	cfg.Blockchain.ChainID = chainID

	if cfg.Blockchain.PollInterval <= 0 {
		return nil, errors.New("poll interval must be positive")
	}

	if cfg.Blockchain.BlockBatchSize == 0 {
		return nil, errors.New("block batch size must be positive")
	}

	if cfg.Database.URL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	if cfg.Server.Port == "" {
		return nil, fmt.Errorf("SERVER_PORT is required")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
