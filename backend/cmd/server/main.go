package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/btcsuite/btcd/chaincfg"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/stankerimov/bitcoin-wallet/internal/api"
	"github.com/stankerimov/bitcoin-wallet/internal/bitcoin"
	"github.com/stankerimov/bitcoin-wallet/internal/config"
	"github.com/stankerimov/bitcoin-wallet/internal/database"
	"github.com/stankerimov/bitcoin-wallet/internal/repository"
	"github.com/stankerimov/bitcoin-wallet/internal/scanner"
	"github.com/stankerimov/bitcoin-wallet/internal/wallet"
)

func main() {
	// Load .env file if exists
	_ = godotenv.Load()

	// Setup logger
	logger := setupLogger()
	log.Logger = logger

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to load configuration")
	}

	logger.Info().Msg("Starting Bitcoin Wallet application")

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Connect to database
	logger.Info().Msg("Connecting to database")
	db, err := database.Connect(ctx, cfg.Database.URL)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(ctx, db, "migrations", logger); err != nil {
		logger.Fatal().Err(err).Msg("Failed to run migrations")
	}

	// Create repository
	repo := repository.New(db)

	// Initialize wallet state
	state, err := repo.GetWalletState(ctx)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to get wallet state")
	}
	if state.XPUB == "" {
		state.XPUB = cfg.XPUB
		if err := repo.UpdateWalletState(ctx, state); err != nil {
			logger.Fatal().Err(err).Msg("Failed to initialize wallet state")
		}
	}

	// Create Bitcoin client
	logger.Info().
		Str("host", cfg.Bitcoin.Host).
		Int("port", cfg.Bitcoin.Port).
		Msg("Connecting to Bitcoin node")
	bitcoinClient := bitcoin.NewClient(cfg.Bitcoin.Host, cfg.Bitcoin.Port, cfg.Bitcoin.User, cfg.Bitcoin.Pass)

	// Test Bitcoin connection
	if err := bitcoinClient.Ping(ctx); err != nil {
		logger.Fatal().Err(err).Msg("Failed to connect to Bitcoin node")
	}

	info, err := bitcoinClient.GetBlockChainInfo(ctx)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to get blockchain info")
	}
	logger.Info().
		Str("chain", info.Chain).
		Int("blocks", info.Blocks).
		Msg("Connected to Bitcoin node")

	// Determine network
	network := &chaincfg.RegressionNetParams
	switch info.Chain {
	case "test":
		network = &chaincfg.TestNet3Params
	case "main":
		network = &chaincfg.MainNetParams
	}

	// Create wallet service
	logger.Info().Msg("Initializing wallet service")
	walletService, err := wallet.NewService(repo, cfg.XPUB, cfg.GapLimit, network)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to create wallet service")
	}

	// Create blockchain scanner
	blockchainScanner := scanner.New(bitcoinClient, repo, walletService, cfg.ScanInterval, logger)

	// Start scanner in background
	go func() {
		if err := blockchainScanner.Start(ctx); err != nil {
			if err != context.Canceled {
				logger.Error().Err(err).Msg("Scanner stopped with error")
			}
		}
	}()

	// Create HTTP handler
	handler := api.NewHandler(walletService, bitcoinClient, logger)
	router := api.NewRouter(handler)

	// Create HTTP server
	addr := fmt.Sprintf(":%d", cfg.API.Port)
	server := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start HTTP server
	go func() {
		logger.Info().Str("addr", addr).Msg("Starting HTTP server")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("HTTP server failed")
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	logger.Info().Msg("Shutting down gracefully")

	// Cancel context to stop scanner
	cancel()

	// Shutdown HTTP server
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error().Err(err).Msg("Failed to shutdown HTTP server gracefully")
	}

	logger.Info().Msg("Application stopped")
}

func setupLogger() zerolog.Logger {
	zerolog.TimeFieldFormat = time.RFC3339

	output := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339,
	}

	level := zerolog.InfoLevel
	if lvl := os.Getenv("LOG_LEVEL"); lvl != "" {
		parsedLevel, err := zerolog.ParseLevel(lvl)
		if err == nil {
			level = parsedLevel
		}
	}

	return zerolog.New(output).Level(level).With().Timestamp().Logger()
}
