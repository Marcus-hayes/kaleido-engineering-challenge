package main

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/config"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/database"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/indexer"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/outbox"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/pkg/blockchain"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err)
	}
	db, err := database.Connect(ctx, cfg.Database.URL)
	if err != nil {
		log.Fatal().Err(err)
	}
	defer db.Close()

	// Blockchain components
	chainClient, err := blockchain.NewClient(ctx, cfg.Blockchain)
	if err != nil {
		log.Fatal().Err(err)
	}
	signer, err := blockchain.NewSigner(cfg.Blockchain.PrivateKey, big.NewInt(cfg.Blockchain.ChainID))
	if err != nil {
		log.Fatal().Err(err)
	}
	indexerClient := indexer.NewClient(chainClient)

	// Repositories
	outboxRepo := outbox.NewRepository(db)
	indexerRepo := indexer.NewRepository(db)

	// Services
	txSvc, err := blockchain.NewTransactionService(chainClient, signer)
	if err != nil {
		log.Fatal().Err(err)
	}
	indexerSvc, err := indexer.NewService(indexerRepo, indexerClient, cfg.Blockchain)
	if err != nil {
		log.Fatal().Err(err)
	}

	// Outbox Worker
	worker := outbox.NewWorker(outboxRepo, txSvc)

	// Verify the last processed/saved block hash still matches the blockchain
	if err := indexerSvc.ValidateCheckpoint(ctx); err != nil {
		log.Fatal().Err(err)
	}

	log.Info().Msg("starting blockchain synchronization services")

	var wg sync.WaitGroup
	errCh := make(chan error, 2)

	wg.Add(2)

	// Outbox worker
	go func() {
		defer wg.Done()

		log.Info().Msg("starting outbox worker")
		worker.Run(ctx)

		if ctx.Err() == nil {
			errCh <- fmt.Errorf("outbox worker stopped unexpectedly")
		}

		log.Info().Msg("outbox worker stopped")
	}()

	// Blockchain indexer
	go func() {
		defer wg.Done()

		log.Info().Msg("starting blockchain indexer")

		err := indexerSvc.Run(ctx)
		if ctx.Err() == nil {
			if err != nil {
				errCh <- fmt.Errorf("blockchain indexer: %w", err)
			} else {
				errCh <- fmt.Errorf("blockchain indexer stopped unexpectedly")
			}
		}

		log.Info().Msg("blockchain indexer stopped")
	}()

	var runErr error

	select {
	case <-ctx.Done():
		log.Info().Msg("shutdown signal received")

	case runErr = <-errCh:
		log.Error().Err(runErr).Msg("background service failed")
		stop()
	}

	wg.Wait()

	log.Info().Msg("blockchain synchronization stopped")
}
