package models

import "time"

// Address represents a derived Bitcoin address
type Address struct {
	ID             int64
	Address        string
	DerivationPath string
	Index          int
	Used           bool
	CreatedAt      time.Time
}

// Transaction represents a Bitcoin transaction
type Transaction struct {
	ID            int64
	TxID          string
	BlockHeight   *int
	Confirmations int
	ReceivedAt    time.Time
}

// UTXO represents an unspent transaction output
type UTXO struct {
	ID          int64
	TxID        string
	Vout        int
	Address     string
	Amount      int64 // satoshis
	Spent       bool
	SpentInTx   *string
	BlockHeight *int
	CreatedAt   time.Time
}

// WalletState represents the current state of the wallet
type WalletState struct {
	ID               int64
	XPUB             string
	LastScannedBlock int
	UpdatedAt        time.Time
}

// Balance represents wallet balance
type Balance struct {
	Confirmed   int64 `json:"confirmed"`
	Unconfirmed int64 `json:"unconfirmed"`
	Total       int64 `json:"total"`
}

// UnusedAddress represents an unused address response
type UnusedAddress struct {
	Address        string `json:"address"`
	DerivationPath string `json:"derivation_path"`
	Index          int    `json:"index"`
}

// UTXOResponse represents a UTXO in API response
type UTXOResponse struct {
	TxID          string `json:"txid"`
	Vout          int    `json:"vout"`
	Address       string `json:"address"`
	Amount        int64  `json:"amount"`
	Confirmations int    `json:"confirmations"`
	BlockHeight   *int   `json:"block_height,omitempty"`
}
