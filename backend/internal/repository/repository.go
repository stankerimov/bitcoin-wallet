package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stankerimov/bitcoin-wallet/internal/models"
)

// Repository handles database operations
type Repository struct {
	db *pgxpool.Pool
}

// New creates a new repository instance
func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// SaveAddress saves a new address to the database
func (r *Repository) SaveAddress(ctx context.Context, addr *models.Address) error {
	query := `INSERT INTO addresses (address, derivation_path, index, used) 
	          VALUES ($1, $2, $3, $4) 
	          ON CONFLICT (address) DO NOTHING
	          RETURNING id`
	err := r.db.QueryRow(ctx, query, addr.Address, addr.DerivationPath, addr.Index, addr.Used).Scan(&addr.ID)
	if err != nil && err.Error() != "no rows in result set" {
		return fmt.Errorf("failed to save address: %w", err)
	}
	return nil
}

// GetAddress retrieves an address by its string value
func (r *Repository) GetAddress(ctx context.Context, address string) (*models.Address, error) {
	addr := &models.Address{}
	query := `SELECT id, address, derivation_path, index, used, created_at 
	          FROM addresses WHERE address = $1`
	err := r.db.QueryRow(ctx, query, address).Scan(
		&addr.ID, &addr.Address, &addr.DerivationPath, &addr.Index, &addr.Used, &addr.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get address: %w", err)
	}
	return addr, nil
}

// GetUnusedAddress returns the first unused address
func (r *Repository) GetUnusedAddress(ctx context.Context) (*models.Address, error) {
	addr := &models.Address{}
	query := `SELECT id, address, derivation_path, index, used, created_at 
	          FROM addresses WHERE used = false 
	          ORDER BY index LIMIT 1`
	err := r.db.QueryRow(ctx, query).Scan(
		&addr.ID, &addr.Address, &addr.DerivationPath, &addr.Index, &addr.Used, &addr.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get unused address: %w", err)
	}
	return addr, nil
}

// GetAddressByIndex returns an address by its index
func (r *Repository) GetAddressByIndex(ctx context.Context, index int) (*models.Address, error) {
	addr := &models.Address{}
	query := `SELECT id, address, derivation_path, index, used, created_at 
	          FROM addresses WHERE index = $1`
	err := r.db.QueryRow(ctx, query, index).Scan(
		&addr.ID, &addr.Address, &addr.DerivationPath, &addr.Index, &addr.Used, &addr.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get address by index: %w", err)
	}
	return addr, nil
}

// MarkAddressUsed marks an address as used
func (r *Repository) MarkAddressUsed(ctx context.Context, address string) error {
	query := `UPDATE addresses SET used = true WHERE address = $1`
	_, err := r.db.Exec(ctx, query, address)
	if err != nil {
		return fmt.Errorf("failed to mark address as used: %w", err)
	}
	return nil
}

// GetMaxAddressIndex returns the maximum address index
func (r *Repository) GetMaxAddressIndex(ctx context.Context) (int, error) {
	var maxIndex int
	query := `SELECT COALESCE(MAX(index), -1) FROM addresses`
	err := r.db.QueryRow(ctx, query).Scan(&maxIndex)
	if err != nil {
		return 0, fmt.Errorf("failed to get max address index: %w", err)
	}
	return maxIndex, nil
}

// SaveUTXO saves a new UTXO to the database
func (r *Repository) SaveUTXO(ctx context.Context, utxo *models.UTXO) error {
	query := `INSERT INTO utxos (txid, vout, address, amount, spent, block_height) 
	          VALUES ($1, $2, $3, $4, $5, $6) 
	          ON CONFLICT (txid, vout) DO UPDATE SET 
	          block_height = EXCLUDED.block_height
	          RETURNING id`
	err := r.db.QueryRow(ctx, query, utxo.TxID, utxo.Vout, utxo.Address, utxo.Amount, utxo.Spent, utxo.BlockHeight).Scan(&utxo.ID)
	if err != nil {
		return fmt.Errorf("failed to save UTXO: %w", err)
	}
	return nil
}

// GetUTXOs returns all unspent UTXOs
func (r *Repository) GetUTXOs(ctx context.Context) ([]*models.UTXO, error) {
	query := `SELECT id, txid, vout, address, amount, spent, spent_in_tx, block_height, created_at 
	          FROM utxos WHERE spent = false ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get UTXOs: %w", err)
	}
	defer rows.Close()

	var utxos []*models.UTXO
	for rows.Next() {
		utxo := &models.UTXO{}
		err := rows.Scan(&utxo.ID, &utxo.TxID, &utxo.Vout, &utxo.Address, &utxo.Amount, &utxo.Spent, &utxo.SpentInTx, &utxo.BlockHeight, &utxo.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan UTXO: %w", err)
		}
		utxos = append(utxos, utxo)
	}
	return utxos, nil
}

// GetBalance calculates wallet balance
func (r *Repository) GetBalance(ctx context.Context, minConfirmations int) (int64, error) {
	query := `SELECT COALESCE(SUM(amount), 0) FROM utxos WHERE spent = false`
	var balance int64
	err := r.db.QueryRow(ctx, query).Scan(&balance)
	if err != nil {
		return 0, fmt.Errorf("failed to get balance: %w", err)
	}
	return balance, nil
}

// GetConfirmedBalance returns balance with at least 1 confirmation
func (r *Repository) GetConfirmedBalance(ctx context.Context) (int64, error) {
	query := `SELECT COALESCE(SUM(u.amount), 0) 
	          FROM utxos u 
	          WHERE u.spent = false AND u.block_height IS NOT NULL`
	var balance int64
	err := r.db.QueryRow(ctx, query).Scan(&balance)
	if err != nil {
		return 0, fmt.Errorf("failed to get confirmed balance: %w", err)
	}
	return balance, nil
}

// GetUnconfirmedBalance returns balance with 0 confirmations
func (r *Repository) GetUnconfirmedBalance(ctx context.Context) (int64, error) {
	query := `SELECT COALESCE(SUM(u.amount), 0) 
	          FROM utxos u 
	          WHERE u.spent = false AND u.block_height IS NULL`
	var balance int64
	err := r.db.QueryRow(ctx, query).Scan(&balance)
	if err != nil {
		return 0, fmt.Errorf("failed to get unconfirmed balance: %w", err)
	}
	return balance, nil
}

// SaveTransaction saves a transaction
func (r *Repository) SaveTransaction(ctx context.Context, tx *models.Transaction) error {
	query := `INSERT INTO transactions (txid, block_height, confirmations) 
	          VALUES ($1, $2, $3) 
	          ON CONFLICT (txid) DO UPDATE SET 
	          block_height = EXCLUDED.block_height,
	          confirmations = EXCLUDED.confirmations
	          RETURNING id`
	err := r.db.QueryRow(ctx, query, tx.TxID, tx.BlockHeight, tx.Confirmations).Scan(&tx.ID)
	if err != nil {
		return fmt.Errorf("failed to save transaction: %w", err)
	}
	return nil
}

// GetWalletState retrieves wallet state
func (r *Repository) GetWalletState(ctx context.Context) (*models.WalletState, error) {
	state := &models.WalletState{}
	query := `SELECT id, xpub, last_scanned_block, updated_at FROM wallet_state WHERE id = 1`
	err := r.db.QueryRow(ctx, query).Scan(&state.ID, &state.XPUB, &state.LastScannedBlock, &state.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet state: %w", err)
	}
	return state, nil
}

// UpdateWalletState updates wallet state
func (r *Repository) UpdateWalletState(ctx context.Context, state *models.WalletState) error {
	query := `UPDATE wallet_state SET xpub = $1, last_scanned_block = $2, updated_at = CURRENT_TIMESTAMP WHERE id = 1`
	_, err := r.db.Exec(ctx, query, state.XPUB, state.LastScannedBlock)
	if err != nil {
		return fmt.Errorf("failed to update wallet state: %w", err)
	}
	return nil
}

// GetAllAddresses returns all addresses for monitoring
func (r *Repository) GetAllAddresses(ctx context.Context) ([]string, error) {
	query := `SELECT address FROM addresses ORDER BY index`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all addresses: %w", err)
	}
	defer rows.Close()

	var addresses []string
	for rows.Next() {
		var addr string
		if err := rows.Scan(&addr); err != nil {
			return nil, fmt.Errorf("failed to scan address: %w", err)
		}
		addresses = append(addresses, addr)
	}
	return addresses, nil
}

// SaveUTXOAndMarkAddress saves UTXO and marks address as used in a single transaction
func (r *Repository) SaveUTXOAndMarkAddress(ctx context.Context, utxo *models.UTXO) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	query := `INSERT INTO utxos (txid, vout, address, amount, spent, block_height) 
	          VALUES ($1, $2, $3, $4, $5, $6) 
	          ON CONFLICT (txid, vout) DO UPDATE SET 
	          block_height = EXCLUDED.block_height
	          RETURNING id`
	err = tx.QueryRow(ctx, query, utxo.TxID, utxo.Vout, utxo.Address, utxo.Amount, utxo.Spent, utxo.BlockHeight).Scan(&utxo.ID)
	if err != nil {
		return fmt.Errorf("failed to save UTXO: %w", err)
	}

	query = `UPDATE addresses SET used = true WHERE address = $1`
	if _, err := tx.Exec(ctx, query, utxo.Address); err != nil {
		return fmt.Errorf("failed to mark address as used: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
