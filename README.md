# Bitcoin Wallet Application

A production-ready Bitcoin wallet application written in Go that monitors the blockchain and tracks wallet balance using HD wallet (BIP32/BIP44) address derivation from an XPUB.

## Features

- ✅ HD Wallet address derivation from XPUB (BIP44)
- ✅ Automatic blockchain scanning and synchronization
- ✅ RESTful HTTP API
- ✅ Real-time balance tracking (confirmed + unconfirmed)
- ✅ UTXO management
- ✅ Address gap limit handling
- ✅ PostgreSQL for persistent storage
- ✅ Docker Compose setup
- ✅ Comprehensive tests (unit + integration)
- ✅ Graceful shutdown
- ✅ Structured logging

## Architecture

### Components

1. **Bitcoin Core (regtest)** - Local Bitcoin node for blockchain operations
2. **PostgreSQL** - Database for wallet state, addresses, and UTXOs
3. **Go Application** - Wallet service with:
   - HD wallet address derivation
   - Blockchain scanner
   - RESTful API server
   - Database repository layer

### Project Structure

```
.
├── backend/
│   ├── cmd/server/          # Application entry point
│   ├── internal/
│   │   ├── api/            # HTTP handlers and routing
│   │   ├── bitcoin/        # Bitcoin RPC client
│   │   ├── config/         # Configuration management
│   │   ├── database/       # Database connection and migrations
│   │   ├── models/         # Domain models
│   │   ├── repository/     # Database access layer
│   │   ├── scanner/        # Blockchain scanner
│   │   └── wallet/         # Wallet service (HD derivation, balance)
│   ├── migrations/         # SQL migrations
│   ├── tests/integration/  # Integration tests
│   ├── Dockerfile          # Application container
│   ├── go.mod              # Go dependencies
│   └── Makefile            # Build commands
├── frontend/               # Web UI (optional)
├── docker-compose.yml      # Production setup
└── README.md               # Documentation
```

## Quick Start

### Prerequisites

- Docker
- Docker Compose

### Running the Application

1. **Clone the repository:**
```bash
git clone <repository-url>
cd bitcoin-wallet-lr
```

2. **Start all services:**
```bash
docker compose up --build
```

This will start:
- Bitcoin Core in regtest mode (ports 18443, 18444)
- PostgreSQL (port 5432)
- Wallet application (port 8080)

3. **Wait for services to be ready** (check logs):
```bash
docker compose logs -f app
```

### API Endpoints

The API is available at `http://localhost:8080/api/v1`

#### 1. Get Balance
```bash
curl http://localhost:8080/api/v1/balance
```

Response:
```json
{
  "confirmed": 1234567,
  "unconfirmed": 50000,
  "total": 1284567
}
```
Values are in satoshis.

#### 2. Get Unused Address
```bash
curl http://localhost:8080/api/v1/address/unused
```

Response:
```json
{
  "address": "bcrt1q...",
  "derivation_path": "m/0/5",
  "index": 5
}
```

#### 3. Get UTXOs
```bash
curl http://localhost:8080/api/v1/utxos
```

Response:
```json
{
  "utxos": [
    {
      "txid": "abc123...",
      "vout": 0,
      "address": "bcrt1q...",
      "amount": 1000000,
      "confirmations": 6,
      "block_height": 105
    }
  ],
  "total": 1
}
```

#### 4. Health Check
```bash
curl http://localhost:8080/api/v1/health
```

Response:
```json
{
  "status": "ok",
  "bitcoin": "connected",
  "block_height": 150
}
```

## Testing the Wallet

### Generate Test Transactions

1. **Access Bitcoin Core container:**
```bash
docker exec -it bitcoin-wallet-bitcoind sh
```

2. **Generate blocks and send funds:**
```bash
# Create wallet
bitcoin-cli -regtest -rpcuser=bitcoin -rpcpassword=password createwallet "test"

# Generate 101 blocks (coinbase maturity)
bitcoin-cli -regtest -rpcuser=bitcoin -rpcpassword=password -generate 101

# Get an unused address from the wallet API
curl http://localhost:8080/api/v1/address/unused

# Send funds to the wallet address
bitcoin-cli -regtest -rpcuser=bitcoin -rpcpassword=password sendtoaddress <address> 1.5

# Generate block to confirm transaction
bitcoin-cli -regtest -rpcuser=bitcoin -rpcpassword=password -generate 1
```

3. **Check wallet balance:**
```bash
curl http://localhost:8080/api/v1/balance
```

## Running Tests

### Unit Tests

```bash
# Using Docker
docker compose run --rm app go test -v ./...

# Or locally with Go installed (from project root)
cd backend && go test -v ./...
```

### Integration Tests

```bash
# Start test environment
docker compose -f docker-compose.test.yml up --build --abort-on-container-exit

# Or using Make
make test-integration
```

### Test Coverage

```bash
go test -v -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

## Configuration

Configuration is done via environment variables (see `.env.example`):

| Variable | Description | Default |
|----------|-------------|---------|
| `XPUB` | Extended public key for address derivation | Required |
| `BITCOIN_RPC_HOST` | Bitcoin Core hostname | `bitcoind` |
| `BITCOIN_RPC_PORT` | Bitcoin Core RPC port | `18443` |
| `BITCOIN_RPC_USER` | Bitcoin Core RPC username | `bitcoin` |
| `BITCOIN_RPC_PASS` | Bitcoin Core RPC password | `password` |
| `DATABASE_URL` | PostgreSQL connection string | See docker-compose.yml |
| `API_PORT` | HTTP API port | `8080` |
| `SCAN_INTERVAL` | Blockchain scan interval | `10s` |
| `GAP_LIMIT` | Address gap limit (BIP44) | `20` |
| `LOG_LEVEL` | Logging level (debug/info/warn/error) | `info` |

### XPUB Configuration

The application uses an XPUB (Extended Public Key) to derive addresses. A test XPUB is provided in `docker-compose.yml`.

**To generate your own XPUB:**

```bash
# Using Bitcoin Core
bitcoin-cli -regtest -rpcuser=bitcoin -rpcpassword=password createwallet "test"
bitcoin-cli -regtest -rpcuser=bitcoin -rpcpassword=password getaddressinfo $(bitcoin-cli -regtest -rpcuser=bitcoin -rpcpassword=password getnewaddress)
```

Or use a tool like [iancoleman's BIP39 tool](https://iancoleman.io/bip39/) to generate test keys.

## Monitoring & Logs

The application uses structured logging (JSON format in production):

```bash
# View application logs
docker compose logs -f app

# View Bitcoin Core logs
docker compose logs -f bitcoind

# View database logs
docker compose logs -f postgres
```

## Stopping the Application

```bash
# Stop all services
docker compose down

# Stop and remove volumes (clean state)
docker compose down -v
```

## Development

### Local Development Setup

1. **Install Go 1.21+**

2. **Install dependencies:**
```bash
cd backend
go mod download
```

3. **Start dependencies (Bitcoin + PostgreSQL):**
```bash
docker compose up bitcoind postgres
```

4. **Run application locally:**
```bash
cd backend
export XPUB="tpubD6NzVbkrYhZ4XgiXtGrdW5XDAPFCL9h7we1vwNCpn8tGbBcgfVYjXyhWo4E1xkh56hjod1RhGjxbaTLV3X4FyWuejifB9jusQ46QzG87VKp"
export BITCOIN_RPC_HOST=localhost
export DATABASE_URL="postgres://wallet:wallet@localhost:5432/bitcoin_wallet?sslmode=disable"
go run cmd/server/main.go
```

### Code Formatting

```bash
make fmt
```

### Linting

```bash
make lint
# Requires golangci-lint: https://golangci-lint.run/usage/install/
```
