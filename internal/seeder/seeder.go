package seeder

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
	"github.com/siddharth200119/db-manager.git/internal/migration"
)

// SeederFile represents a seeder file
type SeederFile struct {
	Path      string
	Name      string
	Timestamp string
}

// GetSeederFiles returns all seeder files sorted by timestamp
func GetSeederFiles(seedersDir string) ([]SeederFile, error) {
	var files []SeederFile

	err := filepath.WalkDir(seedersDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		fileName := d.Name()
		if !strings.HasSuffix(fileName, ".sql") {
			return nil
		}

		// Extract timestamp and name from filename: {timestamp}_{name}.sql
		baseName := strings.TrimSuffix(fileName, ".sql")
		parts := strings.SplitN(baseName, "_", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid seeder file name format: %s", fileName)
		}

		files = append(files, SeederFile{
			Path:      path,
			Name:      fileName,
			Timestamp: parts[0],
		})

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk seeders directory: %w", err)
	}

	// Sort by timestamp
	sort.Slice(files, func(i, j int) bool {
		return files[i].Timestamp < files[j].Timestamp
	})

	return files, nil
}

// FilterSeeders filters seeders based on flags
func FilterSeeders(files []SeederFile, from, to, name string) []SeederFile {
	var filtered []SeederFile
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
		return []SeederFile{}
	}
	if startIdx >= len(files) {
		return []SeederFile{}
	}
	if endIdx > len(files) {
		endIdx = len(files)
	}

	return files[startIdx:endIdx]
}

// ExecuteSeeder executes a seeder file
func ExecuteSeeder(ctx context.Context, db database.Database, file SeederFile) error {
	// Check if already executed
	executed, err := migration.IsSeederExecuted(db, file.Name)
	if err != nil {
		return fmt.Errorf("failed to check seeder status: %w", err)
	}

	if executed {
		fmt.Printf("Skipping %s (already executed)\n", file.Name)
		return nil
	}

	// Read seeder file
	sql, err := os.ReadFile(file.Path)
	if err != nil {
		return fmt.Errorf("failed to read seeder file: %w", err)
	}

	// Execute in transaction
	tx, err := db.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Execute SQL
	if _, err := tx.ExecContext(ctx, string(sql)); err != nil {
		return fmt.Errorf("failed to execute seeder: %w", err)
	}

	// Record seeder within the same transaction
	dialect := db.GetDialect()
	var recordQuery string
	if dialect == config.DialectPostgres {
		recordQuery = `
			INSERT INTO db_management (operation_type, direction, file_name, status, executed_at)
			VALUES ('seeder', NULL, $1, 'completed', CURRENT_TIMESTAMP)
			ON CONFLICT (operation_type, file_name, direction) DO UPDATE
			SET executed_at = CURRENT_TIMESTAMP, status = 'completed', error_message = NULL
		`
	} else if dialect == config.DialectMySQL {
		recordQuery = `
			INSERT INTO db_management (operation_type, direction, file_name, status, executed_at)
			VALUES ('seeder', NULL, ?, 'completed', CURRENT_TIMESTAMP)
			ON DUPLICATE KEY UPDATE
			executed_at = CURRENT_TIMESTAMP, status = 'completed', error_message = NULL
		`
	} else {
		// SQLite
		recordQuery = `
			INSERT OR REPLACE INTO db_management (operation_type, direction, file_name, status, executed_at)
			VALUES ('seeder', NULL, ?, 'completed', CURRENT_TIMESTAMP)
		`
	}

	if _, err := tx.ExecContext(ctx, recordQuery, file.Name); err != nil {
		return fmt.Errorf("failed to record seeder: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	fmt.Printf("✓ Executed %s\n", file.Name)
	return nil
}

// Seed executes seeders
func Seed(db database.Database, seedersDir string, from, to, name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Get all seeder files
	files, err := GetSeederFiles(seedersDir)
	if err != nil {
		return fmt.Errorf("failed to get seeder files: %w", err)
	}

	if len(files) == 0 {
		fmt.Println("No seeder files found")
		return nil
	}

	// Filter seeders
	filtered := FilterSeeders(files, from, to, name)

	if len(filtered) == 0 {
		fmt.Println("No seeders to execute")
		return nil
	}

	fmt.Printf("Executing %d seeder(s)...\n", len(filtered))

	// Execute each seeder
	for _, file := range filtered {
		if err := ExecuteSeeder(ctx, db, file); err != nil {
			return fmt.Errorf("seeder failed: %w", err)
		}
	}

	fmt.Println("All seeders completed successfully")
	return nil
}

