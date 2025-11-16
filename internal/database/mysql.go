package database

import (
	"context"
	"fmt"

	"github.com/siddharth200119/db-manager.git/internal/config"
	_ "github.com/go-sql-driver/mysql"
)

// MySQLDB implements Database interface for MySQL
type MySQLDB struct {
	*baseDB
}

// NewMySQLDB creates a new MySQL database instance
func NewMySQLDB(connStr string) (*MySQLDB, error) {
	db := &MySQLDB{
		baseDB: &baseDB{
			connStr: connStr,
			dialect: config.DialectMySQL,
		},
	}
	return db, nil
}

// CreateManagementTable creates the db_management table for MySQL
func (m *MySQLDB) CreateManagementTable(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS db_management (
		id INT AUTO_INCREMENT PRIMARY KEY,
		operation_type VARCHAR(20) NOT NULL,
		direction VARCHAR(10),
		file_name VARCHAR(255) NOT NULL,
		executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		reverted_at TIMESTAMP NULL,
		status VARCHAR(20) DEFAULT 'completed',
		error_message TEXT,
		UNIQUE KEY unique_operation (operation_type, file_name, direction)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	
	CREATE INDEX idx_db_management_file_name ON db_management(file_name);
	CREATE INDEX idx_db_management_operation_type ON db_management(operation_type);
	`

	if err := m.Exec(ctx, query); err != nil {
		return fmt.Errorf("failed to create management table: %w", err)
	}

	return nil
}

