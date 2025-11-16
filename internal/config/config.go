package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// Dialect represents the database type
type Dialect string

const (
	DialectPostgres Dialect = "postgres"
	DialectMySQL    Dialect = "mysql"
	DialectSQLite   Dialect = "sqlite"
)

// DirectCredentials holds direct database credentials
type DirectCredentials struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"dbname"`
	SSLMode  string `json:"sslmode,omitempty"` // Only for PostgreSQL
}

// Config holds the database configuration
type Config struct {
	Dialect          Dialect                    `json:"dialect"`
	UseEnv           bool                       `json:"use_env"`
	EnvMapping       map[string]string          `json:"env_mapping,omitempty"`
	DirectCredentials *DirectCredentials        `json:"direct_credentials,omitempty"`
}

// ConfigPath returns the path to the config file
func ConfigPath() string {
	return filepath.Join("db-management", "config.json")
}

// LoadConfig loads configuration from db-management/config.json
func LoadConfig() (*Config, error) {
	configPath := ConfigPath()
	
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if err := config.ValidateConfig(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &config, nil
}

// SaveConfig saves configuration to db-management/config.json
func SaveConfig(config *Config) error {
	if err := config.ValidateConfig(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	configPath := ConfigPath()
	configDir := filepath.Dir(configPath)

	// Create directory if it doesn't exist
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// ValidateConfig validates the configuration
func (c *Config) ValidateConfig() error {
	if c.Dialect != DialectPostgres && c.Dialect != DialectMySQL && c.Dialect != DialectSQLite {
		return fmt.Errorf("invalid dialect: must be postgres, mysql, or sqlite")
	}

	if c.UseEnv {
		if c.EnvMapping == nil || len(c.EnvMapping) == 0 {
			return fmt.Errorf("env_mapping is required when use_env is true")
		}
	} else {
		if c.DirectCredentials == nil {
			return fmt.Errorf("direct_credentials is required when use_env is false")
		}
		
		// Validate direct credentials based on dialect
		if c.Dialect == DialectSQLite {
			if c.DirectCredentials.DBName == "" {
				return fmt.Errorf("dbname (path) is required for SQLite")
			}
		} else {
			if c.DirectCredentials.Host == "" {
				return fmt.Errorf("host is required")
			}
			if c.DirectCredentials.Port == "" {
				return fmt.Errorf("port is required")
			}
			if c.DirectCredentials.User == "" {
				return fmt.Errorf("user is required")
			}
			if c.DirectCredentials.DBName == "" {
				return fmt.Errorf("dbname is required")
			}
		}
	}

	return nil
}

// GetConnectionString returns the database connection string based on config
func (c *Config) GetConnectionString() (string, error) {
	if err := c.ValidateConfig(); err != nil {
		return "", err
	}

	if c.UseEnv {
		return c.getConnectionStringFromEnv()
	}
	return c.getConnectionStringFromDirect()
}

// getConnectionStringFromEnv builds connection string from environment variables
func (c *Config) getConnectionStringFromEnv() (string, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	var connStr string

	switch c.Dialect {
	case DialectPostgres:
		host := os.Getenv(c.EnvMapping["DB_HOST"])
		port := os.Getenv(c.EnvMapping["DB_PORT"])
		user := os.Getenv(c.EnvMapping["DB_USER"])
		password := os.Getenv(c.EnvMapping["DB_PASSWORD"])
		dbname := os.Getenv(c.EnvMapping["DB_NAME"])
		sslmode := os.Getenv(c.EnvMapping["DB_SSLMODE"])
		if sslmode == "" {
			sslmode = "disable"
		}
		connStr = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			host, port, user, password, dbname, sslmode)

	case DialectMySQL:
		host := os.Getenv(c.EnvMapping["DB_HOST"])
		port := os.Getenv(c.EnvMapping["DB_PORT"])
		user := os.Getenv(c.EnvMapping["DB_USER"])
		password := os.Getenv(c.EnvMapping["DB_PASSWORD"])
		dbname := os.Getenv(c.EnvMapping["DB_NAME"])
		connStr = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
			user, password, host, port, dbname)

	case DialectSQLite:
		path := os.Getenv(c.EnvMapping["DB_PATH"])
		connStr = path
	}

	return connStr, nil
}

// getConnectionStringFromDirect builds connection string from direct credentials
func (c *Config) getConnectionStringFromDirect() (string, error) {
	cred := c.DirectCredentials
	var connStr string

	switch c.Dialect {
	case DialectPostgres:
		sslmode := cred.SSLMode
		if sslmode == "" {
			sslmode = "disable"
		}
		connStr = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			cred.Host, cred.Port, cred.User, cred.Password, cred.DBName, sslmode)

	case DialectMySQL:
		connStr = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
			cred.User, cred.Password, cred.Host, cred.Port, cred.DBName)

	case DialectSQLite:
		connStr = cred.DBName
	}

	return connStr, nil
}

