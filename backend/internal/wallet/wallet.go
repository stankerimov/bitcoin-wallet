package wallet

import (
	"context"
	"fmt"
	"sync"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/stankerimov/bitcoin-wallet/internal/models"
	"github.com/stankerimov/bitcoin-wallet/internal/repository"
)

// Service handles wallet operations
type Service struct {
	repo      *repository.Repository
	xpub      *hdkeychain.ExtendedKey
	network   *chaincfg.Params
	gapLimit  int
	addrCache map[string]*models.Address
	mu        sync.RWMutex
}

// NewService creates a new wallet service
func NewService(repo *repository.Repository, xpubStr string, gapLimit int, network *chaincfg.Params) (*Service, error) {
	xpub, err := hdkeychain.NewKeyFromString(xpubStr)
	if err != nil {
		return nil, fmt.Errorf("invalid XPUB: %w", err)
	}

	if !xpub.IsForNet(network) {
		return nil, fmt.Errorf("XPUB is not for the specified network")
	}

	return &Service{
		repo:      repo,
		xpub:      xpub,
		network:   network,
		gapLimit:  gapLimit,
		addrCache: make(map[string]*models.Address),
	}, nil
}

// DeriveAddress derives an address at the given index
func (s *Service) DeriveAddress(index int) (string, error) {
	// Derive child key at index (m/0/index for receive addresses)
	childKey, err := s.xpub.Derive(0)
	if err != nil {
		return "", fmt.Errorf("failed to derive account key: %w", err)
	}

	addressKey, err := childKey.Derive(uint32(index))
	if err != nil {
		return "", fmt.Errorf("failed to derive address key at index %d: %w", index, err)
	}

	// Get the public key
	pubKey, err := addressKey.ECPubKey()
	if err != nil {
		return "", fmt.Errorf("failed to get public key: %w", err)
	}

	// Create P2WPKH address (native segwit)
	address, err := btcutil.NewAddressWitnessPubKeyHash(
		btcutil.Hash160(pubKey.SerializeCompressed()),
		s.network,
	)
	if err != nil {
		return "", fmt.Errorf("failed to create address: %w", err)
	}

	return address.EncodeAddress(), nil
}

// GenerateAddresses generates addresses up to the specified index
func (s *Service) GenerateAddresses(ctx context.Context, upToIndex int) error {
	for i := 0; i <= upToIndex; i++ {
		address, err := s.DeriveAddress(i)
		if err != nil {
			return fmt.Errorf("failed to derive address at index %d: %w", i, err)
		}

		addr := &models.Address{
			Address:        address,
			DerivationPath: fmt.Sprintf("m/0/%d", i),
			Index:          i,
			Used:           false,
		}

		if err := s.repo.SaveAddress(ctx, addr); err != nil {
			return fmt.Errorf("failed to save address: %w", err)
		}

		s.mu.Lock()
		s.addrCache[address] = addr
		s.mu.Unlock()
	}

	return nil
}

// EnsureAddressGap ensures there are enough unused addresses
func (s *Service) EnsureAddressGap(ctx context.Context) error {
	maxIndex, err := s.repo.GetMaxAddressIndex(ctx)
	if err != nil {
		return fmt.Errorf("failed to get max address index: %w", err)
	}

	// Generate initial addresses if none exist
	if maxIndex < 0 {
		return s.GenerateAddresses(ctx, s.gapLimit-1)
	}

	// Check if we need more addresses
	unusedAddr, err := s.repo.GetUnusedAddress(ctx)
	if err != nil {
		// No unused addresses, generate more
		return s.GenerateAddresses(ctx, maxIndex+s.gapLimit)
	}

	// If the first unused address index is close to max, generate more
	if maxIndex-unusedAddr.Index < s.gapLimit/2 {
		return s.GenerateAddresses(ctx, maxIndex+s.gapLimit)
	}

	return nil
}

// GetUnusedAddress returns an unused address
func (s *Service) GetUnusedAddress(ctx context.Context) (*models.UnusedAddress, error) {
	// Ensure we have enough addresses
	if err := s.EnsureAddressGap(ctx); err != nil {
		return nil, fmt.Errorf("failed to ensure address gap: %w", err)
	}

	addr, err := s.repo.GetUnusedAddress(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get unused address: %w", err)
	}

	return &models.UnusedAddress{
		Address:        addr.Address,
		DerivationPath: addr.DerivationPath,
		Index:          addr.Index,
	}, nil
}

// GenerateNewAddress generates and returns the next address
func (s *Service) GenerateNewAddress(ctx context.Context) (*models.UnusedAddress, error) {
	// Get the max index
	maxIndex, err := s.repo.GetMaxAddressIndex(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get max address index: %w", err)
	}

	// Generate next address
	nextIndex := maxIndex + 1
	if err := s.GenerateAddresses(ctx, nextIndex); err != nil {
		return nil, fmt.Errorf("failed to generate new address: %w", err)
	}

	// Get the newly generated address
	addr, err := s.repo.GetAddressByIndex(ctx, nextIndex)
	if err != nil {
		return nil, fmt.Errorf("failed to get new address: %w", err)
	}

	return &models.UnusedAddress{
		Address:        addr.Address,
		DerivationPath: addr.DerivationPath,
		Index:          addr.Index,
	}, nil
}

// GetBalance returns wallet balance
func (s *Service) GetBalance(ctx context.Context) (*models.Balance, error) {
	confirmed, err := s.repo.GetConfirmedBalance(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get confirmed balance: %w", err)
	}

	unconfirmed, err := s.repo.GetUnconfirmedBalance(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get unconfirmed balance: %w", err)
	}

	return &models.Balance{
		Confirmed:   confirmed,
		Unconfirmed: unconfirmed,
		Total:       confirmed + unconfirmed,
	}, nil
}

// GetUTXOs returns all unspent outputs
func (s *Service) GetUTXOs(ctx context.Context) ([]*models.UTXO, error) {
	return s.repo.GetUTXOs(ctx)
}

// IsOurAddress checks if an address belongs to this wallet
func (s *Service) IsOurAddress(ctx context.Context, address string) bool {
	s.mu.RLock()
	_, exists := s.addrCache[address]
	s.mu.RUnlock()
	if exists {
		return true
	}

	// Check database
	_, err := s.repo.GetAddress(ctx, address)
	return err == nil
}

// LoadAddressCache loads all addresses into cache
func (s *Service) LoadAddressCache(ctx context.Context) error {
	addresses, err := s.repo.GetAllAddresses(ctx)
	if err != nil {
		return fmt.Errorf("failed to load addresses: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, addr := range addresses {
		addrObj, err := s.repo.GetAddress(ctx, addr)
		if err != nil {
			continue
		}
		s.addrCache[addr] = addrObj
	}

	return nil
}
