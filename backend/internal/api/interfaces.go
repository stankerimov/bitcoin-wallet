package api

import (
	"context"

	"github.com/stankerimov/bitcoin-wallet/internal/bitcoin"
	"github.com/stankerimov/bitcoin-wallet/internal/models"
)

// WalletService defines the interface for wallet operations
type WalletService interface {
	GetBalance(ctx context.Context) (*models.Balance, error)
	GetUnusedAddress(ctx context.Context) (*models.UnusedAddress, error)
	GenerateNewAddress(ctx context.Context) (*models.UnusedAddress, error)
	GetUTXOs(ctx context.Context) ([]*models.UTXO, error)
}

// BitcoinClient defines the interface for Bitcoin RPC operations
type BitcoinClient interface {
	GetBlockCount(ctx context.Context) (int, error)
	Ping(ctx context.Context) error
	GetBlockChainInfo(ctx context.Context) (*bitcoin.BlockChainInfo, error)
}
