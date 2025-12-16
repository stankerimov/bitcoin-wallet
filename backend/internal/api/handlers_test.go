package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stankerimov/bitcoin-wallet/internal/bitcoin"
	"github.com/stankerimov/bitcoin-wallet/internal/models"
)

// Mock wallet service
type mockWalletService struct {
	balance          *models.Balance
	unusedAddr       *models.UnusedAddress
	newAddr          *models.UnusedAddress
	utxos            []*models.UTXO
	balanceErr       error
	unusedAddrErr    error
	generateAddrErr  error
	utxosErr         error
}

func (m *mockWalletService) GetBalance(ctx context.Context) (*models.Balance, error) {
	return m.balance, m.balanceErr
}

func (m *mockWalletService) GetUnusedAddress(ctx context.Context) (*models.UnusedAddress, error) {
	return m.unusedAddr, m.unusedAddrErr
}

func (m *mockWalletService) GenerateNewAddress(ctx context.Context) (*models.UnusedAddress, error) {
	return m.newAddr, m.generateAddrErr
}

func (m *mockWalletService) GetUTXOs(ctx context.Context) ([]*models.UTXO, error) {
	return m.utxos, m.utxosErr
}

// Mock Bitcoin client
type mockBitcoinClient struct {
	blockCount int
	pingErr    error
}

func (m *mockBitcoinClient) GetBlockCount(ctx context.Context) (int, error) {
	return m.blockCount, nil
}

func (m *mockBitcoinClient) Ping(ctx context.Context) error {
	return m.pingErr
}

func (m *mockBitcoinClient) GetBlockChainInfo(ctx context.Context) (*bitcoin.BlockChainInfo, error) {
	return nil, nil
}

func TestGetBalance(t *testing.T) {
	mockWallet := &mockWalletService{
		balance: &models.Balance{
			Confirmed:   1000000,
			Unconfirmed: 50000,
			Total:       1050000,
		},
	}

	mockBitcoin := &mockBitcoinClient{
		blockCount: 100,
	}

	handler := NewHandler(mockWallet, mockBitcoin, zerolog.Nop())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/balance", nil)
	w := httptest.NewRecorder()

	handler.GetBalance(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response models.Balance
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.Confirmed != 1000000 {
		t.Errorf("Expected confirmed balance 1000000, got %d", response.Confirmed)
	}

	if response.Total != 1050000 {
		t.Errorf("Expected total balance 1050000, got %d", response.Total)
	}
}

func TestGetUnusedAddress(t *testing.T) {
	mockWallet := &mockWalletService{
		unusedAddr: &models.UnusedAddress{
			Address:        "bcrt1qtest",
			DerivationPath: "m/0/5",
			Index:          5,
		},
	}

	mockBitcoin := &mockBitcoinClient{
		blockCount: 100,
	}

	handler := NewHandler(mockWallet, mockBitcoin, zerolog.Nop())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/address/unused", nil)
	w := httptest.NewRecorder()

	handler.GetUnusedAddress(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response models.UnusedAddress
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.Address != "bcrt1qtest" {
		t.Errorf("Expected address bcrt1qtest, got %s", response.Address)
	}

	if response.Index != 5 {
		t.Errorf("Expected index 5, got %d", response.Index)
	}
}

func TestHealth(t *testing.T) {
	mockWallet := &mockWalletService{}
	mockBitcoin := &mockBitcoinClient{
		blockCount: 150,
	}

	handler := NewHandler(mockWallet, mockBitcoin, zerolog.Nop())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()

	handler.Health(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response healthResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.Status != "ok" {
		t.Errorf("Expected status ok, got %s", response.Status)
	}

	if response.Bitcoin != "connected" {
		t.Errorf("Expected bitcoin connected, got %s", response.Bitcoin)
	}

	if response.BlockHeight != 150 {
		t.Errorf("Expected block height 150, got %d", response.BlockHeight)
	}
}
