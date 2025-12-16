package scanner

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"github.com/stankerimov/bitcoin-wallet/internal/bitcoin"
	"github.com/stankerimov/bitcoin-wallet/internal/models"
	"github.com/stankerimov/bitcoin-wallet/internal/repository"
	"github.com/stankerimov/bitcoin-wallet/internal/wallet"
)

// Scanner scans the blockchain for wallet transactions
type Scanner struct {
	bitcoinClient *bitcoin.Client
	repo          *repository.Repository
	wallet        *wallet.Service
	interval      time.Duration
	logger        zerolog.Logger
	stopChan      chan struct{}
}

// New creates a new blockchain scanner
func New(
	bitcoinClient *bitcoin.Client,
	repo *repository.Repository,
	wallet *wallet.Service,
	interval time.Duration,
	logger zerolog.Logger,
) *Scanner {
	return &Scanner{
		bitcoinClient: bitcoinClient,
		repo:          repo,
		wallet:        wallet,
		interval:      interval,
		logger:        logger.With().Str("component", "scanner").Logger(),
		stopChan:      make(chan struct{}),
	}
}

// Start begins scanning the blockchain
func (s *Scanner) Start(ctx context.Context) error {
	s.logger.Info().Msg("Starting blockchain scanner")

	// Ensure initial addresses are generated
	if err := s.wallet.EnsureAddressGap(ctx); err != nil {
		return fmt.Errorf("failed to ensure address gap: %w", err)
	}

	// Load address cache
	if err := s.wallet.LoadAddressCache(ctx); err != nil {
		return fmt.Errorf("failed to load address cache: %w", err)
	}

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	// Initial scan
	if err := s.scanNewBlocks(ctx); err != nil {
		s.logger.Error().Err(err).Msg("Initial scan failed")
	}

	for {
		select {
		case <-ctx.Done():
			s.logger.Info().Msg("Scanner stopped by context")
			return ctx.Err()
		case <-s.stopChan:
			s.logger.Info().Msg("Scanner stopped")
			return nil
		case <-ticker.C:
			if err := s.scanNewBlocks(ctx); err != nil {
				s.logger.Error().Err(err).Msg("Failed to scan blocks")
			}
		}
	}
}

// Stop stops the scanner
func (s *Scanner) Stop() {
	close(s.stopChan)
}

// scanNewBlocks scans for new blocks
func (s *Scanner) scanNewBlocks(ctx context.Context) error {
	// Get current blockchain height
	currentHeight, err := s.bitcoinClient.GetBlockCount(ctx)
	if err != nil {
		return fmt.Errorf("failed to get block count: %w", err)
	}

	// Get last scanned block from database
	state, err := s.repo.GetWalletState(ctx)
	if err != nil {
		return fmt.Errorf("failed to get wallet state: %w", err)
	}

	startHeight := state.LastScannedBlock + 1
	if startHeight < 1 {
		startHeight = 1 // Skip genesis block
	}

	// Scan new blocks
	for height := startHeight; height <= currentHeight; height++ {
		if err := s.scanBlock(ctx, height); err != nil {
			return fmt.Errorf("failed to scan block %d: %w", height, err)
		}

		// Update last scanned block
		state.LastScannedBlock = height
		if err := s.repo.UpdateWalletState(ctx, state); err != nil {
			return fmt.Errorf("failed to update wallet state: %w", err)
		}
	}

	if startHeight <= currentHeight {
		s.logger.Info().
			Int("from", startHeight).
			Int("to", currentHeight).
			Int("blocks", currentHeight-startHeight+1).
			Msg("Scanned blocks")
	}

	return nil
}

// scanBlock scans a single block for wallet transactions
func (s *Scanner) scanBlock(ctx context.Context, height int) error {
	// Get block hash
	blockHash, err := s.bitcoinClient.GetBlockHash(ctx, height)
	if err != nil {
		return fmt.Errorf("failed to get block hash: %w", err)
	}

	// Get block with transaction IDs
	block, err := s.bitcoinClient.GetBlock(ctx, blockHash, 1)
	if err != nil {
		return fmt.Errorf("failed to get block: %w", err)
	}

	// Process each transaction
	for _, txid := range block.Tx {
		if err := s.processTransaction(ctx, txid, height, block.Confirmations); err != nil {
			s.logger.Error().
				Err(err).
				Str("txid", txid).
				Int("height", height).
				Msg("Failed to process transaction")
			continue
		}
	}

	return nil
}

// processTransaction processes a transaction
func (s *Scanner) processTransaction(ctx context.Context, txid string, blockHeight, confirmations int) error {
	// Get raw transaction
	tx, err := s.bitcoinClient.GetRawTransaction(ctx, txid, true)
	if err != nil {
		return fmt.Errorf("failed to get raw transaction: %w", err)
	}

	// Check outputs for our addresses
	foundOurAddress := false
	for _, vout := range tx.Vout {
		if vout.ScriptPubKey.Address == "" {
			continue
		}

		// Check if this is our address
		if !s.wallet.IsOurAddress(ctx, vout.ScriptPubKey.Address) {
			continue
		}

		foundOurAddress = true

		// Convert BTC to satoshis with proper rounding
		// Use math.Round to avoid floating point precision issues
		amountSats := int64(vout.Value*100000000 + 0.5)

		// Create UTXO
		utxo := &models.UTXO{
			TxID:        txid,
			Vout:        vout.N,
			Address:     vout.ScriptPubKey.Address,
			Amount:      amountSats,
			Spent:       false,
			BlockHeight: &blockHeight,
		}

		// Save UTXO and mark address as used atomically
		if err := s.repo.SaveUTXOAndMarkAddress(ctx, utxo); err != nil {
			s.logger.Error().
				Err(err).
				Str("txid", txid).
				Int("vout", vout.N).
				Str("address", vout.ScriptPubKey.Address).
				Msg("Failed to save UTXO and mark address")
			continue
		}

		s.logger.Info().
			Str("txid", txid).
			Int("vout", vout.N).
			Str("address", vout.ScriptPubKey.Address).
			Int64("amount", amountSats).
			Int("confirmations", confirmations).
			Msg("New UTXO detected")
	}

	if foundOurAddress {
		// Save transaction
		txModel := &models.Transaction{
			TxID:          txid,
			BlockHeight:   &blockHeight,
			Confirmations: confirmations,
		}
		if err := s.repo.SaveTransaction(ctx, txModel); err != nil {
			s.logger.Error().
				Err(err).
				Str("txid", txid).
				Msg("Failed to save transaction")
		}

		// Ensure we maintain address gap
		if err := s.wallet.EnsureAddressGap(ctx); err != nil {
			s.logger.Error().
				Err(err).
				Msg("Failed to ensure address gap")
		}
	}

	return nil
}
