package database

import (
	"context"
	"fmt"

	"github.com/siddharth200119/db-manager.git/internal/config"
	_ "github.com/mattn/go-sqlite3"
)

// SQLiteDB implements Database interface for SQLite
type SQLiteDB struct {
	*baseDB
}

// NewSQLiteDB creates a new SQLite database instance
func NewSQLiteDB(connStr string) (*SQLiteDB, error) {
	db := &SQLiteDB{
		baseDB: &baseDB{
			connStr: connStr,
			dialect: config.DialectSQLite,
		},
	}
	return db, nil
}

// CreateManagementTable creates the db_management table for SQLite
func (s *SQLiteDB) CreateManagementTable(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS db_management (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		operation_type TEXT NOT NULL,
		direction TEXT,
		file_name TEXT NOT NULL,
		executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		reverted_at TIMESTAMP,
		status TEXT DEFAULT 'completed',
		error_message TEXT,
		UNIQUE(operation_type, file_name, direction)
	);
	
	CREATE INDEX IF NOT EXISTS idx_db_management_file_name ON db_management(file_name);
	CREATE INDEX IF NOT EXISTS idx_db_management_operation_type ON db_management(operation_type);
	`

	if err := s.Exec(ctx, query); err != nil {
		return fmt.Errorf("failed to create management table: %w", err)
	}

	return nil
}

