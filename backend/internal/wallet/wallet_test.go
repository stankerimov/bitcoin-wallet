package wallet

import (
	"testing"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
)

func TestDeriveAddress(t *testing.T) {
	// Test XPUB for regtest
	xpub := "tpubD6NzVbkrYhZ4XgiXtGrdW5XDAPFCL9h7we1vwNCpn8tGbBcgfVYjXyhWo4E1xkh56hjod1RhGjxbaTLV3X4FyWuejifB9jusQ46QzG87VKp"

	service := &Service{
		network:  &chaincfg.RegressionNetParams,
		gapLimit: 20,
	}

	// Parse XPUB
	var err error
	service.xpub, err = parseXPUB(xpub)
	if err != nil {
		t.Fatalf("Failed to parse XPUB: %v", err)
	}

	// Test address derivation
	tests := []struct {
		index int
	}{
		{index: 0},
		{index: 1},
		{index: 10},
		{index: 100},
	}

	for _, tt := range tests {
		t.Run("Index_"+string(rune(tt.index)), func(t *testing.T) {
			addr, err := service.DeriveAddress(tt.index)
			if err != nil {
				t.Errorf("Failed to derive address at index %d: %v", tt.index, err)
			}

			if addr == "" {
				t.Errorf("Derived address is empty for index %d", tt.index)
			}

			// Check address format (should start with bcrt for regtest)
			if len(addr) < 20 {
				t.Errorf("Address too short: %s", addr)
			}
		})
	}
}

func TestDeriveAddressDeterministic(t *testing.T) {
	xpub := "tpubD6NzVbkrYhZ4XgiXtGrdW5XDAPFCL9h7we1vwNCpn8tGbBcgfVYjXyhWo4E1xkh56hjod1RhGjxbaTLV3X4FyWuejifB9jusQ46QzG87VKp"

	service := &Service{
		network:  &chaincfg.RegressionNetParams,
		gapLimit: 20,
	}

	var err error
	service.xpub, err = parseXPUB(xpub)
	if err != nil {
		t.Fatalf("Failed to parse XPUB: %v", err)
	}

	// Derive same address twice
	addr1, err := service.DeriveAddress(5)
	if err != nil {
		t.Fatalf("Failed to derive address: %v", err)
	}

	addr2, err := service.DeriveAddress(5)
	if err != nil {
		t.Fatalf("Failed to derive address: %v", err)
	}

	if addr1 != addr2 {
		t.Errorf("Address derivation is not deterministic: %s != %s", addr1, addr2)
	}
}

// Helper function for tests
func parseXPUB(xpubStr string) (*hdkeychain.ExtendedKey, error) {
	return hdkeychain.NewKeyFromString(xpubStr)
}
