package migration

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/siddharth200119/db-manager.git/internal/config"
	"github.com/siddharth200119/db-manager.git/internal/database"
)

// MigrationFile represents a migration file
type MigrationFile struct {
	Path      string
	Name      string
	Timestamp string
	Direction string // "up" or "down"
}

// GetMigrationFiles returns all migration files sorted by timestamp
func GetMigrationFiles(migrationsDir string, direction string) ([]MigrationFile, error) {
	var files []MigrationFile

	err := filepath.WalkDir(migrationsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		fileName := d.Name()
		if !strings.HasSuffix(fileName, fmt.Sprintf(".%s.sql", direction)) {
			return nil
		}

		// Extract timestamp and name from filename: {timestamp}_{name}.{direction}.sql
		baseName := strings.TrimSuffix(fileName, fmt.Sprintf(".%s.sql", direction))
		parts := strings.SplitN(baseName, "_", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid migration file name format: %s", fileName)
		}

		files = append(files, MigrationFile{
			Path:      path,
			Name:      fileName,
			Timestamp: parts[0],
			Direction: direction,
		})

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk migrations directory: %w", err)
	}

	// Sort by timestamp
	sort.Slice(files, func(i, j int) bool {
		if direction == "up" {
			return files[i].Timestamp < files[j].Timestamp
		}
		// For down migrations, sort in reverse
		return files[i].Timestamp > files[j].Timestamp
	})

	return files, nil
}

// ExecuteMigration executes a migration file
func ExecuteMigration(ctx context.Context, db database.Database, file MigrationFile, forceRemigrate bool) error {
	// Check if already executed
	executed, err := IsMigrationExecuted(db, file.Name)
	if err != nil {
		return fmt.Errorf("failed to check migration status: %w", err)
	}

	if executed && !forceRemigrate {
		fmt.Printf("Skipping %s (already executed)\n", file.Name)
		return nil
	}

	// Read migration file
	sql, err := os.ReadFile(file.Path)
	if err != nil {
		return fmt.Errorf("failed to read migration file: %w", err)
	}

	// Execute in transaction
	tx, err := db.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Execute SQL
	if _, err := tx.ExecContext(ctx, string(sql)); err != nil {
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	// Record migration within the same transaction
	dialect := db.GetDialect()
	var recordQuery string
	if dialect == config.DialectPostgres {
		recordQuery = `
			INSERT INTO db_management (operation_type, direction, file_name, status, executed_at)
			VALUES ('migration', $1, $2, 'completed', CURRENT_TIMESTAMP)
			ON CONFLICT (operation_type, file_name, direction) DO UPDATE
			SET executed_at = CURRENT_TIMESTAMP, status = 'completed', reverted_at = NULL, error_message = NULL
		`
	} else if dialect == config.DialectMySQL {
		recordQuery = `
			INSERT INTO db_management (operation_type, direction, file_name, status, executed_at)
			VALUES ('migration', ?, ?, 'completed', CURRENT_TIMESTAMP)
			ON DUPLICATE KEY UPDATE
			executed_at = CURRENT_TIMESTAMP, status = 'completed', reverted_at = NULL, error_message = NULL
		`
	} else {
		// SQLite
		recordQuery = `
			INSERT OR REPLACE INTO db_management (operation_type, direction, file_name, status, executed_at)
			VALUES ('migration', ?, ?, 'completed', CURRENT_TIMESTAMP)
		`
	}

	if _, err := tx.ExecContext(ctx, recordQuery, file.Direction, file.Name); err != nil {
		return fmt.Errorf("failed to record migration: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	fmt.Printf("✓ Executed %s\n", file.Name)
	return nil
}

// FilterMigrations filters migrations based on flags
func FilterMigrations(files []MigrationFile, from, to, name string) []MigrationFile {
	var filtered []MigrationFile
	startIdx := 0
	endIdx := len(files)

	if name != "" {
		// Filter by specific name
		for _, f := range files {
			if strings.Contains(f.Name, name) {
				filtered = append(filtered, f)
			}
		}
		return filtered
	}

	if from != "" {
		// Find start index
		for i, f := range files {
			if strings.Contains(f.Name, from) {
				startIdx = i
				break
			}
		}
	}

	if to != "" {
		// Find end index
		for i, f := range files {
			if strings.Contains(f.Name, to) {
				endIdx = i + 1
				break
			}
		}
	}

	// Ensure valid slice bounds
	if startIdx > endIdx {
		return []MigrationFile{}
	}
	if startIdx >= len(files) {
		return []MigrationFile{}
	}
	if endIdx > len(files) {
		endIdx = len(files)
	}

	return files[startIdx:endIdx]
}

// Migrate executes migrations
func Migrate(db database.Database, migrationsDir string, from, to, name string, forceRemigrate bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Get all up migration files
	files, err := GetMigrationFiles(migrationsDir, "up")
	if err != nil {
		return fmt.Errorf("failed to get migration files: %w", err)
	}

	if len(files) == 0 {
		fmt.Println("No migration files found")
		return nil
	}

	// Filter migrations
	filtered := FilterMigrations(files, from, to, name)

	if len(filtered) == 0 {
		fmt.Println("No migrations to execute")
		return nil
	}

	fmt.Printf("Executing %d migration(s)...\n", len(filtered))

	// Execute each migration
	for _, file := range filtered {
		if err := ExecuteMigration(ctx, db, file, forceRemigrate); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	fmt.Println("All migrations completed successfully")
	return nil
}

// UndoMigration undoes (reverts) migrations
func UndoMigration(db database.Database, migrationsDir string, from, to, name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Get all down migration files (sorted in reverse order)
	files, err := GetMigrationFiles(migrationsDir, "down")
	if err != nil {
		return fmt.Errorf("failed to get migration files: %w", err)
	}

	if len(files) == 0 {
		fmt.Println("No migration files found")
		return nil
	}

	// For undo, we need to match against up migration names in the filter
	// So we'll filter by converting the search terms to work with down migration names
	// The down migration names are the same as up, just with .down.sql extension
	var filtered []MigrationFile
	if name != "" {
		// Filter by specific name (works with either up or down migration name)
		for _, f := range files {
			upName := strings.Replace(f.Name, ".down.sql", ".up.sql", 1)
			if strings.Contains(f.Name, name) || strings.Contains(upName, name) {
				filtered = append(filtered, f)
			}
		}
	} else {
		// For --from and --to, find indices in the reverse-ordered list
		// Down migrations are sorted newest first, so we need to handle this correctly
		fromIdx := -1
		toIdx := -1

		// Find indices for both from and to
		for i, f := range files {
			upName := strings.Replace(f.Name, ".down.sql", ".up.sql", 1)
			if from != "" && (strings.Contains(f.Name, from) || strings.Contains(upName, from)) {
				fromIdx = i
			}
			if to != "" && (strings.Contains(f.Name, to) || strings.Contains(upName, to)) {
				toIdx = i
			}
		}

		// Determine the slice range
		// Since files are in reverse order (newest first), and we want to revert from oldest to newest
		// --from specifies the oldest migration (higher index in reverse list)
		// --to specifies the newest migration (lower index in reverse list)
		// We want to revert all migrations from --from to --to inclusive
		startIdx := 0
		endIdx := len(files)

		if fromIdx >= 0 && toIdx >= 0 {
			// Both specified: revert range from oldest (fromIdx) to newest (toIdx)
			// In reverse order, fromIdx > toIdx, so we want [toIdx : fromIdx+1]
			if fromIdx > toIdx {
				startIdx = toIdx
				endIdx = fromIdx + 1
			} else {
				startIdx = fromIdx
				endIdx = toIdx + 1
			}
		} else if fromIdx >= 0 {
			// Only --from specified: revert from this migration to the newest (index 0)
			startIdx = 0
			endIdx = fromIdx + 1
		} else if toIdx >= 0 {
			// Only --to specified: revert from newest (index 0) to this migration
			startIdx = 0
			endIdx = toIdx + 1
		}

		// Ensure valid slice bounds
		if startIdx > endIdx {
			filtered = []MigrationFile{}
		} else if startIdx >= len(files) {
			filtered = []MigrationFile{}
		} else {
			if endIdx > len(files) {
				endIdx = len(files)
			}
			filtered = files[startIdx:endIdx]
		}
	}

	if len(filtered) == 0 {
		fmt.Println("No migrations to revert")
		return nil
	}

	fmt.Printf("Reverting %d migration(s)...\n", len(filtered))

	// Execute each down migration
	for _, file := range filtered {
		// Find corresponding up migration name
		upFileName := strings.Replace(file.Name, ".down.sql", ".up.sql", 1)

		// Check if migration was executed
		executed, err := IsMigrationExecuted(db, upFileName)
		if err != nil {
			return fmt.Errorf("failed to check migration status: %w", err)
		}

		if !executed {
			fmt.Printf("Skipping %s (not executed)\n", file.Name)
			continue
		}

		// Read down migration file
		sql, err := os.ReadFile(file.Path)
		if err != nil {
			return fmt.Errorf("failed to read migration file: %w", err)
		}

		// Execute in transaction
		tx, err := db.BeginTx(ctx)
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}
		defer tx.Rollback()

		// Execute SQL
		if _, err := tx.ExecContext(ctx, string(sql)); err != nil {
			return fmt.Errorf("failed to execute migration: %w", err)
		}

		// Record revert within the same transaction
		dialect := db.GetDialect()
		var revertQuery string
		if dialect == config.DialectPostgres {
			revertQuery = `
				UPDATE db_management
				SET reverted_at = CURRENT_TIMESTAMP, status = 'reverted'
				WHERE operation_type = 'migration' AND file_name = $1 AND direction = 'up'
			`
		} else {
			// MySQL and SQLite use ?
			revertQuery = `
				UPDATE db_management
				SET reverted_at = CURRENT_TIMESTAMP, status = 'reverted'
				WHERE operation_type = 'migration' AND file_name = ? AND direction = 'up'
			`
		}

		result, err := tx.ExecContext(ctx, revertQuery, upFileName)
		if err != nil {
			return fmt.Errorf("failed to record revert: %w", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("failed to get rows affected: %w", err)
		}

		if rowsAffected == 0 {
			return fmt.Errorf("migration %s not found or already reverted", upFileName)
		}

		// Commit transaction
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit transaction: %w", err)
		}

		fmt.Printf("✓ Reverted %s\n", file.Name)
	}

	fmt.Println("All migrations reverted successfully")
	return nil
}

