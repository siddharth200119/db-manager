package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/siddharth200119/db-manager.git/internal/config"
)

// Database interface defines methods for database operations
type Database interface {
	Connect() error
	Close() error
	Exec(ctx context.Context, query string, args ...interface{}) error
	Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row
	BeginTx(ctx context.Context) (*sql.Tx, error)
	CreateManagementTable(ctx context.Context) error
	GetDB() *sql.DB
	GetDialect() config.Dialect
}

// NewDatabase creates a new database instance based on config
func NewDatabase(cfg *config.Config) (Database, error) {
	connStr, err := cfg.GetConnectionString()
	if err != nil {
		return nil, fmt.Errorf("failed to get connection string: %w", err)
	}

	switch cfg.Dialect {
	case config.DialectPostgres:
		return NewPostgresDB(connStr)
	case config.DialectMySQL:
		return NewMySQLDB(connStr)
	case config.DialectSQLite:
		return NewSQLiteDB(connStr)
	default:
		return nil, fmt.Errorf("unsupported dialect: %s", cfg.Dialect)
	}
}

// baseDB provides common database functionality
type baseDB struct {
	db        *sql.DB
	connStr   string
	dialect   config.Dialect
}

// Connect establishes a database connection with pooling
func (b *baseDB) Connect() error {
	db, err := sql.Open(b.getDriverName(), b.connStr)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return fmt.Errorf("failed to ping database: %w", err)
	}

	b.db = db
	return nil
}

// Close closes the database connection
func (b *baseDB) Close() error {
	if b.db != nil {
		return b.db.Close()
	}
	return nil
}

// Exec executes a query without returning rows
func (b *baseDB) Exec(ctx context.Context, query string, args ...interface{}) error {
	_, err := b.db.ExecContext(ctx, query, args...)
	return err
}

// Query executes a query that returns rows
func (b *baseDB) Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	return b.db.QueryContext(ctx, query, args...)
}

// QueryRow executes a query that returns a single row
func (b *baseDB) QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row {
	return b.db.QueryRowContext(ctx, query, args...)
}

// BeginTx starts a new transaction
func (b *baseDB) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return b.db.BeginTx(ctx, nil)
}

// GetDB returns the underlying sql.DB instance
func (b *baseDB) GetDB() *sql.DB {
	return b.db
}

// GetDialect returns the database dialect
func (b *baseDB) GetDialect() config.Dialect {
	return b.dialect
}

// getDriverName returns the driver name for the dialect
func (b *baseDB) getDriverName() string {
	switch b.dialect {
	case config.DialectPostgres:
		return "postgres"
	case config.DialectMySQL:
		return "mysql"
	case config.DialectSQLite:
		return "sqlite3"
	default:
		return ""
	}
}

