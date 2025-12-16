-- Bitcoin Wallet Database Schema

-- Table: addresses
CREATE TABLE IF NOT EXISTS addresses (
    id SERIAL PRIMARY KEY,
    address VARCHAR(100) NOT NULL UNIQUE,
    derivation_path VARCHAR(50) NOT NULL,
    index INTEGER NOT NULL,
    used BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_addresses_address ON addresses(address);
CREATE INDEX idx_addresses_used ON addresses(used);
CREATE INDEX idx_addresses_index ON addresses(index);

-- Table: transactions
CREATE TABLE IF NOT EXISTS transactions (
    id SERIAL PRIMARY KEY,
    txid VARCHAR(64) NOT NULL UNIQUE,
    block_height INTEGER,
    confirmations INTEGER DEFAULT 0,
    received_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_transactions_txid ON transactions(txid);
CREATE INDEX idx_transactions_block_height ON transactions(block_height);

-- Table: utxos
CREATE TABLE IF NOT EXISTS utxos (
    id SERIAL PRIMARY KEY,
    txid VARCHAR(64) NOT NULL,
    vout INTEGER NOT NULL,
    address VARCHAR(100) NOT NULL,
    amount BIGINT NOT NULL,
    spent BOOLEAN DEFAULT FALSE,
    spent_in_tx VARCHAR(64),
    block_height INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(txid, vout)
);

CREATE INDEX idx_utxos_txid ON utxos(txid);
CREATE INDEX idx_utxos_address ON utxos(address);
CREATE INDEX idx_utxos_spent ON utxos(spent);
CREATE INDEX idx_utxos_spent_address ON utxos(spent, address);

-- Table: wallet_state
CREATE TABLE IF NOT EXISTS wallet_state (
    id SERIAL PRIMARY KEY,
    xpub TEXT NOT NULL,
    last_scanned_block INTEGER DEFAULT 0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert initial wallet state
INSERT INTO wallet_state (id, xpub, last_scanned_block) VALUES (1, '', 0) ON CONFLICT DO NOTHING;

