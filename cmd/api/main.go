package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/api"
	_ "github.com/Marcus-hayes/kaleido-engineering-challenge/internal/api/swagger"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/audit"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/config"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/database"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/outbox"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/user"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/workorder"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// @title			Property Maintenance API
// @version		1.0
// @description	API for managing property maintenance work orders.
// @description	Supports work order creation, retrieval, listing, and updates.
// @BasePath		/api/v1
// @schemes		http
func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	if gin.Mode() == gin.DebugMode {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	ctx := context.Background()

	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	// Init PostgreSQL
	db, err := database.Connect(ctx, cfg.Database.URL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to PostgreSQL")
	}
	defer db.Close()

	// Repositories (Database abstractions)
	workOrderRepo := workorder.NewRepository(db)
	auditRepo := audit.NewRepository()
	outboxRepo := outbox.NewRepository(db)
	userRepo := user.NewRepository(db)

	// Services (Business Logic)
	userSvc := user.NewService(userRepo)
	auditSvc := audit.NewService(auditRepo)
	outboxSvc := outbox.NewService(outboxRepo)
	workOrderSvc := workorder.NewService(
		db,
		workOrderRepo,
		userRepo,
		auditSvc,
		outboxSvc,
	)

	// Handlers (API endpoints)
	workOrderHandler := workorder.NewHandler(workOrderSvc)
	userHandler := user.NewHandler(userSvc)

	// Register middleware and route-to-handler mappings
	r := api.NewRouter(
		workOrderHandler,
		userHandler,
	)

	if err := r.Run(fmt.Sprintf(":%s", cfg.Server.Port)); err != nil {
		log.Fatal().Err(err).Msg("failed to start API server")
	}
}
