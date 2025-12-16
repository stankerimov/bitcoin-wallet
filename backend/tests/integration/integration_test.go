//go:build integration
// +build integration

package integration

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stankerimov/bitcoin-wallet/internal/models"
)

var (
	apiBaseURL = getAPIBaseURL()
	timeout    = 30 * time.Second
)

func getAPIBaseURL() string {
	if url := os.Getenv("API_URL"); url != "" {
		return url + "/api/v1"
	}
	return "http://app:8080/api/v1"
}

func TestIntegration(t *testing.T) {
	// Wait for services to be ready
	if !waitForAPI(t) {
		t.Fatal("API did not become ready in time")
	}

	// Test health endpoint
	t.Run("Health", testHealth)

	// Test get unused address
	t.Run("GetUnusedAddress", testGetUnusedAddress)

	// Test balance (should be 0 initially)
	t.Run("GetBalanceEmpty", testGetBalanceEmpty)

	// Test UTXOs (should be empty initially)
	t.Run("GetUTXOsEmpty", testGetUTXOsEmpty)
}

func waitForAPI(t *testing.T) bool {
	client := &http.Client{Timeout: 5 * time.Second}
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		resp, err := client.Get(apiBaseURL + "/health")
		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			t.Log("API is ready")
			return true
		}
		if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(2 * time.Second)
	}

	return false
}

func testHealth(t *testing.T) {
	resp, err := http.Get(apiBaseURL + "/health")
	if err != nil {
		t.Fatalf("Failed to call health endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var health struct {
		Status      string `json:"status"`
		Bitcoin     string `json:"bitcoin"`
		BlockHeight int    `json:"block_height"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatalf("Failed to decode health response: %v", err)
	}

	if health.Status != "ok" {
		t.Errorf("Expected status ok, got %s", health.Status)
	}

	t.Logf("Health: %+v", health)
}

func testGetUnusedAddress(t *testing.T) {
	resp, err := http.Get(apiBaseURL + "/address/unused")
	if err != nil {
		t.Fatalf("Failed to get unused address: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var addr models.UnusedAddress
	if err := json.NewDecoder(resp.Body).Decode(&addr); err != nil {
		t.Fatalf("Failed to decode address response: %v", err)
	}

	if addr.Address == "" {
		t.Error("Address is empty")
	}

	if addr.Index < 0 {
		t.Errorf("Invalid index: %d", addr.Index)
	}

	t.Logf("Unused address: %+v", addr)
}

func testGetBalanceEmpty(t *testing.T) {
	resp, err := http.Get(apiBaseURL + "/balance")
	if err != nil {
		t.Fatalf("Failed to get balance: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var balance models.Balance
	if err := json.NewDecoder(resp.Body).Decode(&balance); err != nil {
		t.Fatalf("Failed to decode balance response: %v", err)
	}

	// Initially should be 0
	if balance.Total < 0 {
		t.Errorf("Invalid balance: %d", balance.Total)
	}

	t.Logf("Balance: %+v", balance)
}

func testGetUTXOsEmpty(t *testing.T) {
	resp, err := http.Get(apiBaseURL + "/utxos")
	if err != nil {
		t.Fatalf("Failed to get UTXOs: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var result struct {
		UTXOs []*models.UTXOResponse `json:"utxos"`
		Total int                    `json:"total"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode UTXOs response: %v", err)
	}

	if result.Total < 0 {
		t.Errorf("Invalid UTXO count: %d", result.Total)
	}

	t.Logf("UTXOs: total=%d", result.Total)
}

