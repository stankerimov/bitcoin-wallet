package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

// Connect creates a database connection pool
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test connection
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}

// RunMigrations runs database migrations with version tracking
func RunMigrations(ctx context.Context, pool *pgxpool.Pool, migrationsPath string, logger zerolog.Logger) error {
	logger.Info().Str("path", migrationsPath).Msg("Running database migrations")

	// Read migration files
	files, err := filepath.Glob(filepath.Join(migrationsPath, "*.sql"))
	if err != nil {
		return fmt.Errorf("failed to read migration files: %w", err)
	}

	if len(files) == 0 {
		logger.Warn().Msg("No migration files found")
		return nil
	}

	// Sort files to ensure correct order
	sort.Strings(files)

	// Execute each migration
	appliedCount := 0
	for _, file := range files {
		filename := filepath.Base(file)

		// Check if migration was already applied
		var exists bool
		err := pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)", filename).Scan(&exists)
		if err != nil && err.Error() != "no rows in result set" {
			// Table might not exist yet, ignore for first migration
			if filename != "000_schema_migrations.sql" {
				return fmt.Errorf("failed to check migration status: %w", err)
			}
		}

		if exists {
			logger.Debug().Str("file", filename).Msg("Migration already applied, skipping")
			continue
		}

		logger.Info().Str("file", filename).Msg("Executing migration")

		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", file, err)
		}

		// Execute migration
		if _, err := pool.Exec(ctx, string(content)); err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", file, err)
		}

		// Record migration as applied
		if _, err := pool.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1) ON CONFLICT DO NOTHING", filename); err != nil {
			logger.Warn().Err(err).Str("file", filename).Msg("Failed to record migration, but continuing")
		}

		appliedCount++
	}

	logger.Info().Int("applied", appliedCount).Int("total", len(files)).Msg("Migrations completed successfully")
	return nil
}
