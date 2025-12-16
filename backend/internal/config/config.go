package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds application configuration
type Config struct {
	XPUB         string
	Bitcoin      BitcoinConfig
	Database     DatabaseConfig
	API          APIConfig
	ScanInterval time.Duration
	GapLimit     int
	LogLevel     string
}

// BitcoinConfig holds Bitcoin Core RPC configuration
type BitcoinConfig struct {
	Host string
	Port int
	User string
	Pass string
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	URL string
}

// APIConfig holds API server configuration
type APIConfig struct {
	Port int
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	xpub := getEnv("XPUB", "")
	if xpub == "" {
		return nil, fmt.Errorf("XPUB environment variable is required")
	}

	bitcoinPort, err := strconv.Atoi(getEnv("BITCOIN_RPC_PORT", "18443"))
	if err != nil {
		return nil, fmt.Errorf("invalid BITCOIN_RPC_PORT: %w", err)
	}

	apiPort, err := strconv.Atoi(getEnv("API_PORT", "8080"))
	if err != nil {
		return nil, fmt.Errorf("invalid API_PORT: %w", err)
	}

	scanInterval, err := time.ParseDuration(getEnv("SCAN_INTERVAL", "10s"))
	if err != nil {
		return nil, fmt.Errorf("invalid SCAN_INTERVAL: %w", err)
	}

	gapLimit, err := strconv.Atoi(getEnv("GAP_LIMIT", "20"))
	if err != nil {
		return nil, fmt.Errorf("invalid GAP_LIMIT: %w", err)
	}

	databaseURL := getEnv("DATABASE_URL", "postgres://wallet:wallet@localhost:5432/bitcoin_wallet?sslmode=disable")

	return &Config{
		XPUB: xpub,
		Bitcoin: BitcoinConfig{
			Host: getEnv("BITCOIN_RPC_HOST", "localhost"),
			Port: bitcoinPort,
			User: getEnv("BITCOIN_RPC_USER", "bitcoin"),
			Pass: getEnv("BITCOIN_RPC_PASS", "password"),
		},
		Database: DatabaseConfig{
			URL: databaseURL,
		},
		API: APIConfig{
			Port: apiPort,
		},
		ScanInterval: scanInterval,
		GapLimit:     gapLimit,
		LogLevel:     getEnv("LOG_LEVEL", "info"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
