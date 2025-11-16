package migration

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/siddharth200119/db-manager.git/internal/config"
	"github.com/siddharth200119/db-manager.git/internal/database"
)

// convertPlaceholders converts ? placeholders to database-specific format
func convertPlaceholders(query string, dialect config.Dialect) string {
	if dialect == config.DialectPostgres {
		// PostgreSQL uses $1, $2, etc.
		parts := strings.Split(query, "?")
		if len(parts) == 1 {
			return query
		}
		result := parts[0]
		for i := 1; i < len(parts); i++ {
			result += fmt.Sprintf("$%d%s", i, parts[i])
		}
		return result
	}
	// MySQL and SQLite use ?
	return query
}

// RecordMigration records a migration execution in the management table
func RecordMigration(db database.Database, fileName, direction string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dialect := db.GetDialect()
	
	// Build query based on dialect
	var query string
	if dialect == config.DialectPostgres {
		query = `
			INSERT INTO db_management (operation_type, direction, file_name, status, executed_at)
			VALUES ('migration', $1, $2, 'completed', CURRENT_TIMESTAMP)
			ON CONFLICT (operation_type, file_name, direction) DO UPDATE
			SET executed_at = CURRENT_TIMESTAMP, status = 'completed', reverted_at = NULL, error_message = NULL
		`
	} else if dialect == config.DialectMySQL {
		query = `
			INSERT INTO db_management (operation_type, direction, file_name, status, executed_at)
			VALUES ('migration', ?, ?, 'completed', CURRENT_TIMESTAMP)
			ON DUPLICATE KEY UPDATE
			executed_at = CURRENT_TIMESTAMP, status = 'completed', reverted_at = NULL, error_message = NULL
		`
	} else {
		// SQLite
		query = `
			INSERT OR REPLACE INTO db_management (operation_type, direction, file_name, status, executed_at)
			VALUES ('migration', ?, ?, 'completed', CURRENT_TIMESTAMP)
		`
	}

	_, err := db.GetDB().ExecContext(ctx, query, direction, fileName)
	if err != nil {
		return fmt.Errorf("failed to record migration: %w", err)
	}

	return nil
}

// IsMigrationExecuted checks if a migration has been executed
func IsMigrationExecuted(db database.Database, fileName string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dialect := db.GetDialect()
	query := convertPlaceholders(`
		SELECT COUNT(*) FROM db_management
		WHERE operation_type = 'migration' AND file_name = ? AND direction = 'up' AND status = 'completed'
	`, dialect)

	var count int
	err := db.GetDB().QueryRowContext(ctx, query, fileName).Scan(&count)
	if err != nil && err != sql.ErrNoRows {
		return false, fmt.Errorf("failed to check migration status: %w", err)
	}

	return count > 0, nil
}

// RecordSeeder records a seeder execution in the management table
func RecordSeeder(db database.Database, fileName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dialect := db.GetDialect()
	var query string
	
	if dialect == config.DialectPostgres {
		query = `
			INSERT INTO db_management (operation_type, direction, file_name, status, executed_at)
			VALUES ('seeder', NULL, $1, 'completed', CURRENT_TIMESTAMP)
			ON CONFLICT (operation_type, file_name, direction) DO UPDATE
			SET executed_at = CURRENT_TIMESTAMP, status = 'completed', error_message = NULL
		`
	} else if dialect == config.DialectMySQL {
		query = `
			INSERT INTO db_management (operation_type, direction, file_name, status, executed_at)
			VALUES ('seeder', NULL, ?, 'completed', CURRENT_TIMESTAMP)
			ON DUPLICATE KEY UPDATE
			executed_at = CURRENT_TIMESTAMP, status = 'completed', error_message = NULL
		`
	} else {
		// SQLite
		query = `
			INSERT OR REPLACE INTO db_management (operation_type, direction, file_name, status, executed_at)
			VALUES ('seeder', NULL, ?, 'completed', CURRENT_TIMESTAMP)
		`
	}

	_, err := db.GetDB().ExecContext(ctx, query, fileName)
	if err != nil {
		return fmt.Errorf("failed to record seeder: %w", err)
	}

	return nil
}

// IsSeederExecuted checks if a seeder has been executed
func IsSeederExecuted(db database.Database, fileName string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dialect := db.GetDialect()
	query := convertPlaceholders(`
		SELECT COUNT(*) FROM db_management
		WHERE operation_type = 'seeder' AND file_name = ? AND status = 'completed'
	`, dialect)

	var count int
	err := db.GetDB().QueryRowContext(ctx, query, fileName).Scan(&count)
	if err != nil && err != sql.ErrNoRows {
		return false, fmt.Errorf("failed to check seeder status: %w", err)
	}

	return count > 0, nil
}

// RecordRevert records a migration revert in the management table
func RecordRevert(db database.Database, fileName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dialect := db.GetDialect()
	query := convertPlaceholders(`
		UPDATE db_management
		SET reverted_at = CURRENT_TIMESTAMP, status = 'reverted'
		WHERE operation_type = 'migration' AND file_name = ? AND direction = 'up'
	`, dialect)

	result, err := db.GetDB().ExecContext(ctx, query, fileName)
	if err != nil {
		return fmt.Errorf("failed to record revert: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("migration %s not found or already reverted", fileName)
	}

	return nil
}

// GetExecutedMigrations returns a list of executed migration file names
func GetExecutedMigrations(db database.Database) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		SELECT file_name FROM db_management
		WHERE operation_type = 'migration' AND direction = 'up' AND status = 'completed'
		ORDER BY executed_at ASC
	`

	rows, err := db.GetDB().QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query executed migrations: %w", err)
	}
	defer rows.Close()

	var migrations []string
	for rows.Next() {
		var fileName string
		if err := rows.Scan(&fileName); err != nil {
			return nil, fmt.Errorf("failed to scan migration: %w", err)
		}
		migrations = append(migrations, fileName)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating migrations: %w", err)
	}

	return migrations, nil
}

