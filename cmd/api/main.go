package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MobasirSarkar/ems/internal/platform/database"
	"github.com/MobasirSarkar/ems/internal/platform/logger"
	"github.com/rs/zerolog/log"
)

func main() {
	// 1. Initialize Logger
	logger.Init(true) // Debug mode enabled for bootstrap
	log.Info().Msg("EMS API starting...")

	// 2. Setup Context and Signal Handling
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 3. Database Connection
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://ems_user:ems_password@localhost:5432/ems?sslmode=disable"
	}

	db, err := database.Connect(ctx, database.Config{
		URL:             dbURL,
		MaxOpenConns:    25,
		MaxIdleConns:    25,
		ConnMaxLifetime: 5 * time.Minute,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer func() {
		log.Info().Msg("Closing database connection...")
		if err := db.Close(); err != nil {
			log.Error().Err(err).Msg("Error closing database")
		}
	}()

	log.Info().Msg("Database connected and tuned")

	// 4. Placeholder for Valkey/Redis
	log.Info().Msg("Valkey (Cache) infrastructure ready (via docker-compose)")

	// 5. Wait for Shutdown
	log.Info().Msg("API is running. Press CTRL+C to stop.")

	<-ctx.Done()

	log.Info().Msg("Shutting down gracefully...")

	// Final cleanup period
	_, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Info().Msg("EMS API stopped")
}
