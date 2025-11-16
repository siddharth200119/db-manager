package database

import (
	"context"
	"fmt"

	"github.com/siddharth200119/db-manager.git/internal/config"
	_ "github.com/lib/pq"
)

// PostgresDB implements Database interface for PostgreSQL
type PostgresDB struct {
	*baseDB
}

// NewPostgresDB creates a new PostgreSQL database instance
func NewPostgresDB(connStr string) (*PostgresDB, error) {
	db := &PostgresDB{
		baseDB: &baseDB{
			connStr: connStr,
			dialect: config.DialectPostgres,
		},
	}
	return db, nil
}

// CreateManagementTable creates the db_management table for PostgreSQL
func (p *PostgresDB) CreateManagementTable(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS db_management (
		id SERIAL PRIMARY KEY,
		operation_type VARCHAR(20) NOT NULL,
		direction VARCHAR(10),
		file_name VARCHAR(255) NOT NULL,
		executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		reverted_at TIMESTAMP,
		status VARCHAR(20) DEFAULT 'completed',
		error_message TEXT,
		UNIQUE(operation_type, file_name, direction)
	);
	
	CREATE INDEX IF NOT EXISTS idx_db_management_file_name ON db_management(file_name);
	CREATE INDEX IF NOT EXISTS idx_db_management_operation_type ON db_management(operation_type);
	`

	if err := p.Exec(ctx, query); err != nil {
		return fmt.Errorf("failed to create management table: %w", err)
	}

	return nil
}

