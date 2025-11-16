//go:build integration

package test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/siddharth200119/db-manager.git/internal/config"
	"github.com/siddharth200119/db-manager.git/internal/database"
	"github.com/siddharth200119/db-manager.git/internal/migration"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostgresIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	cfg := &config.Config{
		Dialect: config.DialectPostgres,
		UseEnv:  false,
		DirectCredentials: &config.DirectCredentials{
			Host:     "localhost",
			Port:     "5432",
			User:     "testuser",
			Password: "testpass",
			DBName:   "testdb",
			SSLMode:  "disable",
		},
	}

	testDatabase(t, cfg)
}

func TestMySQLIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	cfg := &config.Config{
		Dialect: config.DialectMySQL,
		UseEnv:  false,
		DirectCredentials: &config.DirectCredentials{
			Host:     "localhost",
			Port:     "3306",
			User:     "testuser",
			Password: "testpass",
			DBName:   "testdb",
		},
	}

	testDatabase(t, cfg)
}

func TestSQLiteIntegration(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	cfg := &config.Config{
		Dialect: config.DialectSQLite,
		UseEnv:  false,
		DirectCredentials: &config.DirectCredentials{
			DBName: dbPath,
		},
	}

	testDatabase(t, cfg)
}

func testDatabase(t *testing.T, cfg *config.Config) {
	// Create database instance
	db, err := database.NewDatabase(cfg)
	require.NoError(t, err)

	// Connect
	err = db.Connect()
	require.NoError(t, err)
	defer db.Close()

	// Create management table
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = db.CreateManagementTable(ctx)
	require.NoError(t, err)

	// Test migration tracking
	testMigration := "20240316150405_test_migration.up.sql"
	
	// Check not executed
	executed, err := migration.IsMigrationExecuted(db, testMigration)
	require.NoError(t, err)
	assert.False(t, executed)

	// Record migration
	err = migration.RecordMigration(db, testMigration, "up")
	require.NoError(t, err)

	// Check executed
	executed, err = migration.IsMigrationExecuted(db, testMigration)
	require.NoError(t, err)
	assert.True(t, executed)

	// Test seeder tracking
	testSeeder := "20240316150405_test_seeder.sql"
	
	// Check not executed
	executed, err = migration.IsSeederExecuted(db, testSeeder)
	require.NoError(t, err)
	assert.False(t, executed)

	// Record seeder
	err = migration.RecordSeeder(db, testSeeder)
	require.NoError(t, err)

	// Check executed
	executed, err = migration.IsSeederExecuted(db, testSeeder)
	require.NoError(t, err)
	assert.True(t, executed)

	// Test revert
	err = migration.RecordRevert(db, testMigration)
	require.NoError(t, err)

	// Get executed migrations
	migrations, err := migration.GetExecutedMigrations(db)
	require.NoError(t, err)
	assert.Contains(t, migrations, testMigration)
}

func TestConfigSaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	originalPath := config.ConfigPath
	defer func() {
		config.ConfigPath = originalPath
	}()

	config.ConfigPath = func() string {
		return filepath.Join(tmpDir, "config.json")
	}

	cfg := &config.Config{
		Dialect: config.DialectPostgres,
		UseEnv:  false,
		DirectCredentials: &config.DirectCredentials{
			Host:     "localhost",
			Port:     "5432",
			User:     "testuser",
			Password: "testpass",
			DBName:   "testdb",
			SSLMode:  "disable",
		},
	}

	// Save
	err := config.SaveConfig(cfg)
	require.NoError(t, err)

	// Load
	loaded, err := config.LoadConfig()
	require.NoError(t, err)

	assert.Equal(t, cfg.Dialect, loaded.Dialect)
	assert.Equal(t, cfg.UseEnv, loaded.UseEnv)
	assert.Equal(t, cfg.DirectCredentials.Host, loaded.DirectCredentials.Host)
}

func TestMigrationFileCreation(t *testing.T) {
	tmpDir := t.TempDir()
	migrationsDir := filepath.Join(tmpDir, "migrations")
	require.NoError(t, os.MkdirAll(migrationsDir, 0755))

	// Create test migration files
	upFile := filepath.Join(migrationsDir, "20240316150405_test.up.sql")
	downFile := filepath.Join(migrationsDir, "20240316150405_test.down.sql")

	require.NoError(t, os.WriteFile(upFile, []byte("CREATE TABLE test (id INT);"), 0644))
	require.NoError(t, os.WriteFile(downFile, []byte("DROP TABLE test;"), 0644))

	// Test file reading
	upContent, err := os.ReadFile(upFile)
	require.NoError(t, err)
	assert.Contains(t, string(upContent), "CREATE TABLE")
}

