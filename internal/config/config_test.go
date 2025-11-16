package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_ValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid postgres with direct credentials",
			config: &Config{
				Dialect: DialectPostgres,
				UseEnv:  false,
				DirectCredentials: &DirectCredentials{
					Host:     "localhost",
					Port:     "5432",
					User:     "testuser",
					Password: "testpass",
					DBName:   "testdb",
					SSLMode:  "disable",
				},
			},
			wantErr: false,
		},
		{
			name: "valid mysql with direct credentials",
			config: &Config{
				Dialect: DialectMySQL,
				UseEnv:  false,
				DirectCredentials: &DirectCredentials{
					Host:     "localhost",
					Port:     "3306",
					User:     "testuser",
					Password: "testpass",
					DBName:   "testdb",
				},
			},
			wantErr: false,
		},
		{
			name: "valid sqlite with direct credentials",
			config: &Config{
				Dialect: DialectSQLite,
				UseEnv:  false,
				DirectCredentials: &DirectCredentials{
					DBName: "/tmp/test.db",
				},
			},
			wantErr: false,
		},
		{
			name: "valid postgres with env mapping",
			config: &Config{
				Dialect: DialectPostgres,
				UseEnv:  true,
				EnvMapping: map[string]string{
					"DB_HOST":     "DB_HOST",
					"DB_PORT":     "DB_PORT",
					"DB_USER":     "DB_USER",
					"DB_PASSWORD": "DB_PASSWORD",
					"DB_NAME":     "DB_NAME",
					"DB_SSLMODE":  "DB_SSLMODE",
				},
			},
			wantErr: false,
		},
		{
			name: "invalid dialect",
			config: &Config{
				Dialect: "invalid",
				UseEnv:  false,
			},
			wantErr: true,
		},
		{
			name: "use_env true but no env_mapping",
			config: &Config{
				Dialect: DialectPostgres,
				UseEnv:  true,
			},
			wantErr: true,
		},
		{
			name: "use_env false but no direct_credentials",
			config: &Config{
				Dialect: DialectPostgres,
				UseEnv:  false,
			},
			wantErr: true,
		},
		{
			name: "postgres missing required fields",
			config: &Config{
				Dialect: DialectPostgres,
				UseEnv:  false,
				DirectCredentials: &DirectCredentials{
					Host: "localhost",
					// Missing other fields
				},
			},
			wantErr: true,
		},
		{
			name: "sqlite missing dbname",
			config: &Config{
				Dialect: DialectSQLite,
				UseEnv:  false,
				DirectCredentials: &DirectCredentials{
					// Missing DBName
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.ValidateConfig()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConfig_SaveAndLoad(t *testing.T) {
	// Create temporary directory for testing
	tmpDir := t.TempDir()
	originalPath := ConfigPath
	defer func() {
		ConfigPath = originalPath
	}()

	ConfigPath = func() string {
		return filepath.Join(tmpDir, "config.json")
	}

	config := &Config{
		Dialect: DialectPostgres,
		UseEnv:  false,
		DirectCredentials: &DirectCredentials{
			Host:     "localhost",
			Port:     "5432",
			User:     "testuser",
			Password: "testpass",
			DBName:   "testdb",
			SSLMode:  "disable",
		},
	}

	// Save config
	err := SaveConfig(config)
	require.NoError(t, err)

	// Load config
	loadedConfig, err := LoadConfig()
	require.NoError(t, err)

	// Verify loaded config
	assert.Equal(t, config.Dialect, loadedConfig.Dialect)
	assert.Equal(t, config.UseEnv, loadedConfig.UseEnv)
	assert.Equal(t, config.DirectCredentials.Host, loadedConfig.DirectCredentials.Host)
	assert.Equal(t, config.DirectCredentials.Port, loadedConfig.DirectCredentials.Port)
	assert.Equal(t, config.DirectCredentials.User, loadedConfig.DirectCredentials.User)
	assert.Equal(t, config.DirectCredentials.Password, loadedConfig.DirectCredentials.Password)
	assert.Equal(t, config.DirectCredentials.DBName, loadedConfig.DirectCredentials.DBName)
}

func TestConfig_GetConnectionString(t *testing.T) {
	tests := []struct {
		name           string
		config         *Config
		setupEnv       func()
		expectedPrefix string
		wantErr        bool
	}{
		{
			name: "postgres direct credentials",
			config: &Config{
				Dialect: DialectPostgres,
				UseEnv:  false,
				DirectCredentials: &DirectCredentials{
					Host:     "localhost",
					Port:     "5432",
					User:     "testuser",
					Password: "testpass",
					DBName:   "testdb",
					SSLMode:  "disable",
				},
			},
			expectedPrefix: "host=localhost",
			wantErr:        false,
		},
		{
			name: "mysql direct credentials",
			config: &Config{
				Dialect: DialectMySQL,
				UseEnv:  false,
				DirectCredentials: &DirectCredentials{
					Host:     "localhost",
					Port:     "3306",
					User:     "testuser",
					Password: "testpass",
					DBName:   "testdb",
				},
			},
			expectedPrefix: "testuser:testpass@tcp",
			wantErr:        false,
		},
		{
			name: "sqlite direct credentials",
			config: &Config{
				Dialect: DialectSQLite,
				UseEnv:  false,
				DirectCredentials: &DirectCredentials{
					DBName: "/tmp/test.db",
				},
			},
			expectedPrefix: "/tmp/test.db",
			wantErr:        false,
		},
		{
			name: "postgres with env",
			config: &Config{
				Dialect: DialectPostgres,
				UseEnv:  true,
				EnvMapping: map[string]string{
					"DB_HOST":     "TEST_DB_HOST",
					"DB_PORT":     "TEST_DB_PORT",
					"DB_USER":     "TEST_DB_USER",
					"DB_PASSWORD": "TEST_DB_PASSWORD",
					"DB_NAME":     "TEST_DB_NAME",
					"DB_SSLMODE":  "TEST_DB_SSLMODE",
				},
			},
			setupEnv: func() {
				os.Setenv("TEST_DB_HOST", "localhost")
				os.Setenv("TEST_DB_PORT", "5432")
				os.Setenv("TEST_DB_USER", "testuser")
				os.Setenv("TEST_DB_PASSWORD", "testpass")
				os.Setenv("TEST_DB_NAME", "testdb")
				os.Setenv("TEST_DB_SSLMODE", "disable")
			},
			expectedPrefix: "host=localhost",
			wantErr:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setupEnv != nil {
				tt.setupEnv()
			}

			connStr, err := tt.config.GetConnectionString()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Contains(t, connStr, tt.expectedPrefix)
			}
		})
	}
}

