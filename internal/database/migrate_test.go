package database

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/pop-dog/wyd/internal/config"
)

// TestAutomaticDatabaseMigrations validates that database migrations create all required tables and indexes.
// **Feature: wyd-media-tracker, Property 35: Automatic database migrations**
// **Validates: Requirements 8.5**
func TestAutomaticDatabaseMigrations(t *testing.T) {
	// Skip if no test database is available
	if os.Getenv("TEST_DB_HOST") == "" {
		t.Skip("Skipping database migration test: TEST_DB_HOST not set")
	}

	tests := []struct {
		name     string
		dbName   string
		wantTables []string
		wantIndexes []string
	}{
		{
			name:   "migration creates all required tables",
			dbName: "test_migration_tables",
			wantTables: []string{
				"users",
				"media_items",
				"books", 
				"games",
				"tracking_entries",
				"magic_links",
			},
			wantIndexes: []string{
				"idx_users_email",
				"idx_media_items_type",
				"idx_books_isbn",
				"idx_games_steam_app_id", 
				"idx_tracking_entries_user_id",
				"idx_magic_links_token",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.DatabaseConfig{
				Host:     getTestEnv("TEST_DB_HOST", "localhost"),
				Port:     getTestEnv("TEST_DB_PORT", "5432"),
				User:     getTestEnv("TEST_DB_USER", "postgres"),
				Password: getTestEnv("TEST_DB_PASSWORD", "postgres"),
				DBName:   tt.dbName,
				SSLMode:  "disable",
			}

			// Create test database
			err := createTestDatabase(cfg)
			require.NoError(t, err, "Failed to create test database")
			defer dropTestDatabase(cfg)

			// Run migrations
			err = runMigrationsWithPath(cfg, getMigrationsPath())
			require.NoError(t, err, "Migration should succeed")

			// Connect to verify results
			db, err := Connect(cfg)
			require.NoError(t, err, "Should connect to migrated database")
			defer db.Close()

			// Verify all required tables exist
			for _, table := range tt.wantTables {
				exists, err := tableExists(db, table)
				require.NoError(t, err, "Should check table existence without error")
				assert.True(t, exists, "Required table %s should exist", table)
			}

			// Verify all required indexes exist
			for _, index := range tt.wantIndexes {
				exists, err := indexExists(db, index)
				require.NoError(t, err, "Should check index existence without error")
				assert.True(t, exists, "Required index %s should exist", index)
			}
		})
	}
}

// TestMigrationIdempotency tests that running migrations multiple times is safe.
func TestMigrationIdempotency(t *testing.T) {
	if os.Getenv("TEST_DB_HOST") == "" {
		t.Skip("Skipping database migration test: TEST_DB_HOST not set")
	}

	tests := []struct {
		name   string
		dbName string
	}{
		{
			name:   "running migrations twice should be safe",
			dbName: "test_idempotency",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.DatabaseConfig{
				Host:     getTestEnv("TEST_DB_HOST", "localhost"),
				Port:     getTestEnv("TEST_DB_PORT", "5432"),
				User:     getTestEnv("TEST_DB_USER", "postgres"),
				Password: getTestEnv("TEST_DB_PASSWORD", "postgres"),
				DBName:   tt.dbName,
				SSLMode:  "disable",
			}

			// Create test database
			err := createTestDatabase(cfg)
			require.NoError(t, err)
			defer dropTestDatabase(cfg)

			// Run migrations first time
			err = runMigrationsWithPath(cfg, getMigrationsPath())
			require.NoError(t, err, "First migration run should succeed")

			// Run migrations second time - should not fail
			err = runMigrationsWithPath(cfg, getMigrationsPath())
			assert.NoError(t, err, "Running migrations twice should not fail")

			// Verify tables still exist
			db, err := Connect(cfg)
			require.NoError(t, err)
			defer db.Close()

			exists, err := tableExists(db, "users")
			require.NoError(t, err)
			assert.True(t, exists, "Users table should exist after running migrations twice")
		})
	}
}

// Helper functions

func getTestEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func createTestDatabase(cfg *config.DatabaseConfig) error {
	// Connect to postgres database to create test database
	adminCfg := *cfg
	adminCfg.DBName = "postgres"
	
	db, err := Connect(&adminCfg)
	if err != nil {
		return fmt.Errorf("failed to connect to admin database: %w", err)
	}
	defer db.Close()

	// Terminate active connections to the database
	_, err = db.Exec(`
		SELECT pg_terminate_backend(pid)
		FROM pg_stat_activity
		WHERE datname = $1 AND pid <> pg_backend_pid()
	`, cfg.DBName)
	if err != nil {
		// Ignore errors here as the database might not exist
	}

	// Drop database if it exists
	_, err = db.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS %s", cfg.DBName))
	if err != nil {
		return fmt.Errorf("failed to drop database %s: %w", cfg.DBName, err)
	}

	// Create test database
	_, err = db.Exec(fmt.Sprintf("CREATE DATABASE %s", cfg.DBName))
	if err != nil {
		return fmt.Errorf("failed to create database %s: %w", cfg.DBName, err)
	}
	
	return nil
}

func dropTestDatabase(cfg *config.DatabaseConfig) error {
	// Connect to postgres database to drop test database
	adminCfg := *cfg
	adminCfg.DBName = "postgres"
	
	db, err := Connect(&adminCfg)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS %s", cfg.DBName))
	return err
}

func tableExists(db *DB, tableName string) (bool, error) {
	var exists bool
	query := `
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = $1
		)`
	err := db.QueryRow(query, tableName).Scan(&exists)
	return exists, err
}

func indexExists(db *DB, indexName string) (bool, error) {
	var exists bool
	query := `
		SELECT EXISTS (
			SELECT FROM pg_indexes 
			WHERE schemaname = 'public' 
			AND indexname = $1
		)`
	err := db.QueryRow(query, indexName).Scan(&exists)
	return exists, err
}

// getMigrationsPath returns the absolute path to the migrations directory.
func getMigrationsPath() string {
	_, filename, _, _ := runtime.Caller(0)
	projectRoot := filepath.Dir(filepath.Dir(filepath.Dir(filename)))
	return filepath.Join(projectRoot, "migrations")
}

// runMigrationsWithPath runs migrations with a specific migrations path.
func runMigrationsWithPath(cfg *config.DatabaseConfig, migrationsPath string) error {
	// Connect to database for migrations
	db, err := Connect(cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to database for migrations: %w", err)
	}
	defer db.Close()

	// Create postgres driver instance
	driver, err := postgres.WithInstance(db.DB, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("failed to create postgres driver: %w", err)
	}

	// Create migrate instance with absolute path
	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%s", migrationsPath),
		"postgres",
		driver,
	)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}

	// Run migrations
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}