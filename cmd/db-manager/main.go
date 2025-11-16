package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/siddharth200119/db-manager.git/internal/config"
	"github.com/siddharth200119/db-manager.git/internal/database"
	"github.com/siddharth200119/db-manager.git/internal/migration"
	"github.com/siddharth200119/db-manager.git/internal/seeder"
	"github.com/siddharth200119/db-manager.git/internal/tui"
	"github.com/spf13/cobra"
)

var version = "0.1.0"

var rootCmd = &cobra.Command{
	Use:   "db-manager",
	Short: "A cross-platform database migration and seeding tool",
	Long:  `DB Manager is a tool for managing database migrations and seeders across PostgreSQL, MySQL, and SQLite.`,
	Version: version,
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize database configuration",
	Long:  "Initialize database configuration using an interactive TUI",
	RunE:  runInit,
}

var createMigrationCmd = &cobra.Command{
	Use:   "migration",
	Short: "Create a new migration",
	Long:  "Create a new migration with up and down SQL files",
	RunE:  runCreateMigration,
}

var createSeederCmd = &cobra.Command{
	Use:   "seeder",
	Short: "Create a new seeder",
	Long:  "Create a new seeder SQL file",
	RunE:  runCreateSeeder,
}

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Run migrations",
	Long:  "Execute pending database migrations",
	RunE:  runMigrate,
}

var undoCmd = &cobra.Command{
	Use:   "undo",
	Short: "Undo migrations",
	Long:  "Revert executed migrations",
	RunE:  runUndo,
}

var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Run seeders",
	Long:  "Execute database seeders",
	RunE:  runSeed,
}

func init() {
	rootCmd.AddCommand(initCmd)
	
	// Create subcommands
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create migration or seeder files",
	}
	createCmd.AddCommand(createMigrationCmd)
	createCmd.AddCommand(createSeederCmd)
	rootCmd.AddCommand(createCmd)

	// Migration subcommands
	migrationCmd := &cobra.Command{
		Use:   "migration",
		Short: "Migration operations",
	}
	migrationCmd.AddCommand(undoCmd)
	rootCmd.AddCommand(migrationCmd)

	rootCmd.AddCommand(migrateCmd)
	rootCmd.AddCommand(seedCmd)

	// Flags for create migration
	createMigrationCmd.Flags().StringP("name", "n", "", "Migration name (required)")
	createMigrationCmd.MarkFlagRequired("name")

	// Flags for create seeder
	createSeederCmd.Flags().StringP("name", "n", "", "Seeder name (required)")
	createSeederCmd.MarkFlagRequired("name")

	// Flags for migrate
	migrateCmd.Flags().String("from", "", "Start from this migration")
	migrateCmd.Flags().String("to", "", "Migrate up to this migration")
	migrateCmd.Flags().String("name", "", "Migrate only this specific migration")
	migrateCmd.Flags().Bool("force-remigrate", false, "Re-run already executed migrations")

	// Flags for undo
	undoCmd.Flags().String("from", "", "Start from this migration")
	undoCmd.Flags().String("to", "", "Revert up to this migration")
	undoCmd.Flags().String("name", "", "Revert only this specific migration")

	// Flags for seed
	seedCmd.Flags().String("from", "", "Start from this seeder")
	seedCmd.Flags().String("to", "", "Seed up to this seeder")
	seedCmd.Flags().String("name", "", "Seed only this specific seeder")
}

func runInit(cmd *cobra.Command, args []string) error {
	// Check if config already exists
	configPath := config.ConfigPath()
	if _, err := os.Stat(configPath); err == nil {
		fmt.Printf("Configuration already exists at %s\n", configPath)
		fmt.Println("Delete it first if you want to reinitialize.")
		return nil
	}

	// Run TUI to get configuration
	cfg, err := tui.GetConfigFromTUI()
	if err != nil {
		return fmt.Errorf("failed to get configuration: %w", err)
	}

	// Create db-management directory
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Create migrations and seeders directories
	migrationsDir := filepath.Join(configDir, "migrations")
	seedersDir := filepath.Join(configDir, "seeders")
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		return fmt.Errorf("failed to create migrations directory: %w", err)
	}
	if err := os.MkdirAll(seedersDir, 0755); err != nil {
		return fmt.Errorf("failed to create seeders directory: %w", err)
	}

	// Save config
	if err := config.SaveConfig(cfg); err != nil {
		// Cleanup on error
		os.RemoveAll(configDir)
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Println("\n✓ Configuration saved successfully")

	// Test database connection
	fmt.Println("Testing database connection...")
	db, err := database.NewDatabase(cfg)
	if err != nil {
		os.RemoveAll(configDir)
		return fmt.Errorf("failed to create database instance: %w", err)
	}

	if err := db.Connect(); err != nil {
		db.Close()
		os.RemoveAll(configDir)
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	// Create management table
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.CreateManagementTable(ctx); err != nil {
		db.Close()
		os.RemoveAll(configDir)
		return fmt.Errorf("failed to create management table: %w", err)
	}

	fmt.Println("✓ Database connection successful")
	fmt.Println("✓ Management table created")
	fmt.Printf("\nConfiguration initialized at: %s\n", configPath)
	return nil
}

func runCreateMigration(cmd *cobra.Command, args []string) error {
	name, _ := cmd.Flags().GetString("name")
	if name == "" {
		return fmt.Errorf("migration name is required")
	}

	// Generate timestamp
	timestamp := time.Now().Format("20060102150405")

	// Create migration files
	migrationsDir := filepath.Join("db-management", "migrations")
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		return fmt.Errorf("failed to create migrations directory: %w", err)
	}

	upFile := filepath.Join(migrationsDir, fmt.Sprintf("%s_%s.up.sql", timestamp, name))
	downFile := filepath.Join(migrationsDir, fmt.Sprintf("%s_%s.down.sql", timestamp, name))

	upContent := fmt.Sprintf("-- Migration: %s\n-- Created: %s\n-- Direction: UP\n\n", name, time.Now().Format(time.RFC3339))
	downContent := fmt.Sprintf("-- Migration: %s\n-- Created: %s\n-- Direction: DOWN\n\n", name, time.Now().Format(time.RFC3339))

	if err := os.WriteFile(upFile, []byte(upContent), 0644); err != nil {
		return fmt.Errorf("failed to create up migration file: %w", err)
	}

	if err := os.WriteFile(downFile, []byte(downContent), 0644); err != nil {
		return fmt.Errorf("failed to create down migration file: %w", err)
	}

	fmt.Printf("✓ Created migration: %s_%s\n", timestamp, name)
	fmt.Printf("  Up:   %s\n", upFile)
	fmt.Printf("  Down: %s\n", downFile)
	return nil
}

func runCreateSeeder(cmd *cobra.Command, args []string) error {
	name, _ := cmd.Flags().GetString("name")
	if name == "" {
		return fmt.Errorf("seeder name is required")
	}

	// Generate timestamp
	timestamp := time.Now().Format("20060102150405")

	// Create seeder file
	seedersDir := filepath.Join("db-management", "seeders")
	if err := os.MkdirAll(seedersDir, 0755); err != nil {
		return fmt.Errorf("failed to create seeders directory: %w", err)
	}

	seederFile := filepath.Join(seedersDir, fmt.Sprintf("%s_%s.sql", timestamp, name))
	content := fmt.Sprintf("-- Seeder: %s\n-- Created: %s\n\n", name, time.Now().Format(time.RFC3339))

	if err := os.WriteFile(seederFile, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to create seeder file: %w", err)
	}

	fmt.Printf("✓ Created seeder: %s_%s\n", timestamp, name)
	fmt.Printf("  File: %s\n", seederFile)
	return nil
}

func runMigrate(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	db, err := database.NewDatabase(cfg)
	if err != nil {
		return fmt.Errorf("failed to create database instance: %w", err)
	}

	if err := db.Connect(); err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	// Ensure management table exists
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.CreateManagementTable(ctx); err != nil {
		return fmt.Errorf("failed to create management table: %w", err)
	}

	from, _ := cmd.Flags().GetString("from")
	to, _ := cmd.Flags().GetString("to")
	name, _ := cmd.Flags().GetString("name")
	forceRemigrate, _ := cmd.Flags().GetBool("force-remigrate")

	migrationsDir := filepath.Join("db-management", "migrations")
	return migration.Migrate(db, migrationsDir, from, to, name, forceRemigrate)
}

func runUndo(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	db, err := database.NewDatabase(cfg)
	if err != nil {
		return fmt.Errorf("failed to create database instance: %w", err)
	}

	if err := db.Connect(); err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	// Ensure management table exists
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.CreateManagementTable(ctx); err != nil {
		return fmt.Errorf("failed to create management table: %w", err)
	}

	from, _ := cmd.Flags().GetString("from")
	to, _ := cmd.Flags().GetString("to")
	name, _ := cmd.Flags().GetString("name")

	migrationsDir := filepath.Join("db-management", "migrations")
	return migration.UndoMigration(db, migrationsDir, from, to, name)
}

func runSeed(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	db, err := database.NewDatabase(cfg)
	if err != nil {
		return fmt.Errorf("failed to create database instance: %w", err)
	}

	if err := db.Connect(); err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	// Ensure management table exists
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.CreateManagementTable(ctx); err != nil {
		return fmt.Errorf("failed to create management table: %w", err)
	}

	from, _ := cmd.Flags().GetString("from")
	to, _ := cmd.Flags().GetString("to")
	name, _ := cmd.Flags().GetString("name")

	seedersDir := filepath.Join("db-management", "seeders")
	return seeder.Seed(db, seedersDir, from, to, name)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

