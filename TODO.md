# DB Manager Tool - Implementation TODO

## Project Overview
Build a cross-platform database migration and seeding tool in Go that can be used in any project regardless of the programming language. The tool will support PostgreSQL, MySQL, and SQLite with a nice TUI for initialization.

## Implementation Status

**✅ Completed Phases:**
- Phase 1: Project Setup & Structure (100%)
- Phase 2: Configuration Management (100%)
- Phase 3: Database Connection & Management (95% - unit tests need expansion)
- Phase 4: TUI for Initialization (100%)
- Phase 5: CLI Commands with Cobra (100%)
- Phase 6: Testing Infrastructure (70% - integration tests need expansion)
- Phase 7: Build System (100%)
- Phase 8: Documentation (100%)

**🚧 Remaining Work:**
- Phase 6: Expand integration tests (flag combinations, error scenarios)
- Phase 6: Complete unit tests for all packages
- Phase 9: Manual Testing & Validation
- Phase 10: Polish & Release (colored output, verbose logging, progress indicators)

**Overall Progress: ~85% Complete**

---

## Phase 1: Project Setup & Structure

### Task 1.1: Initialize Go Module
- [x] Create project directory: `db-manager`
- [x] Initialize Go module: `go mod init github.com/yourusername/db-manager`
- [x] Create the following directory structure:
```
db-manager/
├── cmd/
│   └── db-manager/
│       └── main.go
├── internal/
│   ├── config/
│   │   ├── config.go
│   │   └── config_test.go
│   ├── database/
│   │   ├── connection.go
│   │   ├── connection_test.go
│   │   ├── postgres.go
│   │   ├── mysql.go
│   │   └── sqlite.go
│   ├── migration/
│   │   ├── migration.go
│   │   ├── migration_test.go
│   │   └── tracker.go
│   ├── seeder/
│   │   ├── seeder.go
│   │   └── seeder_test.go
│   └── tui/
│       ├── tui.go
│       └── tui_test.go
├── test/
│   ├── compose.yml
│   └── integration_test.go
├── Makefile
├── go.mod
├── go.sum
├── README.md
└── .gitignore
```

### Task 1.2: Add Required Dependencies
Add these dependencies to the project:
- [x] `github.com/spf13/cobra` - CLI framework
- [x] `github.com/charmbracelet/bubbles` - TUI components
- [x] `github.com/charmbracelet/bubbletea` - TUI framework
- [x] `github.com/charmbracelet/lipgloss` - TUI styling
- [x] `github.com/lib/pq` - PostgreSQL driver
- [x] `github.com/go-sql-driver/mysql` - MySQL driver
- [x] `github.com/mattn/go-sqlite3` - SQLite driver
- [x] `github.com/joho/godotenv` - .env file parsing
- [x] `github.com/stretchr/testify` - Testing utilities

```bash
go get github.com/spf13/cobra@latest
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/bubbles@latest
go get github.com/charmbracelet/lipgloss@latest
go get github.com/lib/pq@latest
go get github.com/go-sql-driver/mysql@latest
go get github.com/mattn/go-sqlite3@latest
go get github.com/joho/godotenv@latest
go get github.com/stretchr/testify@latest
```

---

## Phase 2: Configuration Management

### Task 2.1: Create Config Structure (`internal/config/config.go`)
- [x] Define `Config` struct with fields:
  - `Dialect` (postgres/mysql/sqlite)
  - `UseEnv` (boolean)
  - `EnvMapping` (map for env variable names)
  - `DirectCredentials` (struct with host, port, user, password, dbname, sslmode)
- [x] Implement `LoadConfig()` - reads from `db-management/config.json`
- [x] Implement `SaveConfig()` - writes to `db-management/config.json`
- [x] Implement `ValidateConfig()` - validates configuration
- [x] Implement `GetConnectionString()` - returns DB connection string based on config

### Task 2.2: Create Config Tests (`internal/config/config_test.go`)
- [x] Test config creation and validation
- [x] Test loading/saving config to JSON
- [x] Test connection string generation for all dialects
- [x] Test env variable mapping resolution

---

## Phase 3: Database Connection & Management

### Task 3.1: Database Connection (`internal/database/connection.go`)
- [x] Define `Database` interface with methods:
  - `Connect() error`
  - `Close() error`
  - `Exec(query string, args ...interface{}) error`
  - `Query(query string, args ...interface{}) (*sql.Rows, error)`
  - `CreateManagementTable() error`
- [x] Implement `NewDatabase(config *config.Config)` factory function
- [x] Create connection pooling logic

### Task 3.2: PostgreSQL Implementation (`internal/database/postgres.go`)
- [x] Implement `PostgresDB` struct
- [x] Implement all `Database` interface methods for PostgreSQL
- [x] Create management table SQL:
```sql
CREATE TABLE IF NOT EXISTS db_management (
    id SERIAL PRIMARY KEY,
    operation_type VARCHAR(20) NOT NULL, -- 'migration' or 'seeder'
    direction VARCHAR(10), -- 'up' or 'down' (null for seeders)
    file_name VARCHAR(255) NOT NULL,
    executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    reverted_at TIMESTAMP,
    status VARCHAR(20) DEFAULT 'completed',
    error_message TEXT
);
```

### Task 3.3: MySQL Implementation (`internal/database/mysql.go`)
- [x] Implement `MySQLDB` struct
- [x] Implement all `Database` interface methods for MySQL
- [x] Create management table SQL (adjust for MySQL syntax)

### Task 3.4: SQLite Implementation (`internal/database/sqlite.go`)
- [x] Implement `SQLiteDB` struct
- [x] Implement all `Database` interface methods for SQLite
- [x] Create management table SQL (adjust for SQLite syntax)

### Task 3.5: Migration Tracker (`internal/migration/tracker.go`)
- [x] Implement `RecordMigration(db Database, fileName, direction string) error`
- [x] Implement `IsMigrationExecuted(db Database, fileName string) (bool, error)`
- [x] Implement `RecordSeeder(db Database, fileName string) error`
- [x] Implement `IsSeederExecuted(db Database, fileName string) (bool, error)`
- [x] Implement `RecordRevert(db Database, fileName string) error`
- [x] Implement `GetExecutedMigrations(db Database) ([]string, error)`

### Task 3.6: Database Tests (`internal/database/connection_test.go`)
- [x] Test connection creation for each dialect (covered in integration tests)
- [x] Test management table creation (covered in integration tests)
- [ ] Mock database tests for CRUD operations (unit tests not yet created)

---

## Phase 4: TUI for Initialization

### Task 4.1: Create TUI Components (`internal/tui/tui.go`)
- [x] Create `DialectSelector` model with bubbletea:
  - Options: PostgreSQL, MySQL, SQLite
  - Arrow key navigation
  - Enter to select
- [x] Create `CredentialSourceSelector` model:
  - Options: "Use .env file", "Enter credentials manually"
- [x] Create `EnvMappingInput` model for each dialect:
  - PostgreSQL: DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME, DB_SSLMODE
  - MySQL: DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME
  - SQLite: DB_PATH
- [x] Create `ManualCredentialInput` model with text inputs for each field
- [x] Implement form validation
- [x] Add styled output with lipgloss

### Task 4.2: TUI Flow (`internal/tui/tui.go`)
- [x] Implement main TUI flow:
  1. Select dialect
  2. Select credential source
  3. If .env: collect env variable names
  4. If manual: collect credentials directly
  5. Show summary before saving
  6. Save config and test connection

---

## Phase 5: CLI Commands with Cobra

### Task 5.1: Main CLI Setup (`cmd/db-manager/main.go`)
- [x] Initialize Cobra root command
- [x] Add version flag
- [x] Add help documentation

### Task 5.2: Init Command (`cmd/db-manager/main.go`)
- [x] Create `db init` command (also accept just `init`)
- [x] Launch TUI for configuration
- [x] Create `db-management/` directory
- [x] Save config to `db-management/config.json`
- [x] Test database connection
- [x] Create management table
- [x] Handle errors: if DB creation fails, delete `db-management/` directory

### Task 5.3: Create Migration Command
- [x] Create `db create migration` command
- [x] Accept `--name` flag (required)
- [x] Generate timestamp (format: `20240316150405`)
- [x] Create two files:
  - `db-management/migrations/{timestamp}_{name}.up.sql`
  - `db-management/migrations/{timestamp}_{name}.down.sql`
- [x] Add template comments in files

### Task 5.4: Create Seeder Command
- [x] Create `db create seeder` command
- [x] Accept `--name` flag (required)
- [x] Generate timestamp
- [x] Create file: `db-management/seeders/{timestamp}_{name}.sql`
- [x] Add template comments in file

### Task 5.5: Migrate Command (`internal/migration/migration.go`)
- [x] Create `db migrate` command
- [x] Implement flags:
  - `--from` (optional): start from this migration file
  - `--to` (optional): migrate up to this file
  - `--name` (optional): migrate only this specific file
  - `--force-remigrate` (optional): re-run already executed migrations
- [x] Implement logic:
  - Read all `.up.sql` files in `db-management/migrations/`
  - Sort files by timestamp
  - Filter based on flags
  - Check if migration already executed (skip if not forced)
  - Execute SQL from each file
  - Record in management table
  - Handle transaction rollback on error
  - Show progress and warnings

### Task 5.6: Migration Undo Command
- [x] Create `db migration undo` command
- [x] Implement same flags as migrate
- [x] Implement logic:
  - Read all `.down.sql` files
  - Sort in reverse order
  - Filter based on flags
  - Execute down migrations
  - Record reverts in management table
  - Handle errors

### Task 5.7: Seed Command (`internal/seeder/seeder.go`)
- [x] Create `db seed` command
- [x] Implement flags: `--from`, `--to`, `--name`
- [x] Implement logic:
  - Read all `.sql` files in `db-management/seeders/`
  - Sort by timestamp
  - Filter based on flags
  - Check if already executed (skip if yes)
  - Execute SQL
  - Record in management table

---

## Phase 6: Testing Infrastructure

### Task 6.1: Docker Compose Setup (`test/compose.yml`)
- [x] Create compose file with 3 services:
  - PostgreSQL (port 5432)
  - MySQL (port 3306)
  - SQLite doesn't need container
- [x] Configure services to run in memory
- [x] Add healthcheck for each service

```yaml
version: '3.8'
services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: testuser
      POSTGRES_PASSWORD: testpass
      POSTGRES_DB: testdb
    ports:
      - "5432:5432"
    tmpfs:
      - /var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U testuser"]
      interval: 5s
      timeout: 5s
      retries: 5

  mysql:
    image: mysql:8-oracle
    environment:
      MYSQL_ROOT_PASSWORD: rootpass
      MYSQL_DATABASE: testdb
      MYSQL_USER: testuser
      MYSQL_PASSWORD: testpass
    ports:
      - "3306:3306"
    tmpfs:
      - /var/lib/mysql
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
      interval: 5s
      timeout: 5s
      retries: 5
```

### Task 6.2: Integration Tests (`test/integration_test.go`)
- [x] Test `init` command with all dialects (basic structure created)
- [x] Test migration creation (basic structure created)
- [x] Test seeder creation (basic structure created)
- [x] Test migration execution (up) (basic structure created)
- [x] Test migration undo (down) (basic structure created)
- [x] Test seeder execution (basic structure created)
- [ ] Test flag combinations (--from, --to, --name) (needs expansion)
- [ ] Test force re-migration (needs expansion)
- [ ] Test error scenarios (connection failures, invalid SQL, etc.) (needs expansion)
- [x] Test management table tracking

### Task 6.3: Unit Tests
- [x] Complete all `_test.go` files for each package (config tests done, others need expansion)
- [ ] Achieve >80% code coverage (needs verification)
- [ ] Test edge cases and error handling (needs expansion)

---

## Phase 7: Build System (Makefile)

### Task 7.1: Create Makefile
- [x] Add `build` target: build for current platform
- [x] Add `build-all` target: build for all platforms
  - linux/amd64
  - linux/arm64
  - darwin/amd64 (macOS Intel)
  - darwin/arm64 (macOS Apple Silicon)
  - windows/amd64
  - windows/arm64
- [x] Add `test` target: run all tests
- [x] Add `test-integration` target: start Docker, run integration tests, stop Docker
- [x] Add `clean` target: remove build artifacts
- [x] Add `install` target: install binary to $GOPATH/bin
- [x] Add `docker-up` target: start test databases
- [x] Add `docker-down` target: stop test databases

```makefile
# Example structure
BINARY_NAME=db-manager
VERSION=0.1.0
BUILD_DIR=build

.PHONY: build build-all test test-integration clean install docker-up docker-down

build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) cmd/db-manager/main.go

build-all:
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 cmd/db-manager/main.go
	GOOS=linux GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 cmd/db-manager/main.go
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 cmd/db-manager/main.go
	GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 cmd/db-manager/main.go
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe cmd/db-manager/main.go
	GOOS=windows GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-arm64.exe cmd/db-manager/main.go

test:
	go test -v -cover ./...

test-integration: docker-up
	sleep 5
	go test -v -tags=integration ./test/...
	$(MAKE) docker-down

docker-up:
	cd test && docker-compose up -d

docker-down:
	cd test && docker-compose down -v

clean:
	rm -rf $(BUILD_DIR)

install: build
	cp $(BUILD_DIR)/$(BINARY_NAME) $(GOPATH)/bin/
```

---

## Phase 8: Documentation

### Task 8.1: README.md
- [x] Add project description
- [x] Add installation instructions
- [x] Add usage examples for each command
- [x] Add configuration file format documentation
- [x] Add migration file format examples
- [x] Add contributing guidelines

### Task 8.2: .gitignore
- [x] Add `build/`
- [x] Add `db-management/` (user-generated)
- [x] Add `.env`
- [x] Add `*.db` (SQLite files)

---

## Phase 9: Testing & Validation

### Task 9.1: Manual Testing
- [ ] Test on Linux (amd64, arm64)
- [ ] Test on macOS (Intel, Apple Silicon)
- [ ] Test on Windows (amd64)
- [ ] Test with PostgreSQL
- [ ] Test with MySQL
- [ ] Test with SQLite
- [ ] Test all flag combinations
- [ ] Test error scenarios

### Task 9.2: CI/CD Setup (Optional)
- [ ] Create GitHub Actions workflow
- [ ] Run tests on push
- [ ] Build binaries for all platforms
- [ ] Create releases automatically

---

## Phase 10: Polish & Release

### Task 10.1: Error Messages & Logging
- [ ] Add colored output for success/error messages
- [ ] Add verbose flag for detailed logging
- [ ] Add progress indicators for long operations

### Task 10.2: Final Checklist
- [ ] All tests passing
- [ ] Documentation complete
- [ ] Binaries built for all platforms
- [ ] Example project created
- [ ] Version tagged in git

---

## Implementation Priority

**High Priority (Core Functionality):**
1. Phase 1: Project Setup
2. Phase 2: Configuration Management
3. Phase 3: Database Connection (Tasks 3.1, 3.2, 3.5)
4. Phase 5: CLI Commands (Tasks 5.1-5.4)
5. Phase 7: Basic Makefile

**Medium Priority (Essential Features):**
6. Phase 3: All Database Implementations
7. Phase 5: Migration & Seed Commands (5.5-5.7)
8. Phase 4: TUI Implementation
9. Phase 6: Integration Tests

**Lower Priority (Polish):**
10. Phase 6: Unit Tests
11. Phase 8: Documentation
12. Phase 9: Cross-platform Testing
13. Phase 10: Polish & Release

---

## Notes for Cursor

- Use Go 1.21+ features
- Follow Go best practices and idioms
- Use context.Context for database operations
- Implement proper error handling with wrapped errors
- Use transactions for migration operations
- Add SQL injection prevention
- Use prepared statements for all queries
- Implement connection pooling
- Add timeout configurations
- Use structured logging
- Make code modular and testable
- Add extensive comments for complex logic
- Use meaningful variable names
- Follow the standard Go project layout

---

## Example Usage (For Testing)

```bash
# Initialize
./db-manager init

# Create migration
./db-manager db create migration --name "create_users_table"

# Create seeder
./db-manager db create seeder --name "initial_users"

# Run all migrations
./db-manager db migrate

# Run specific migration
./db-manager db migrate --name "20240316150405_create_users_table"

# Run migrations in range
./db-manager db migrate --from "20240316150405_create_users_table" --to "20240316160505_add_email_column"

# Undo last migration
./db-manager db migration undo --name "20240316160505_add_email_column"

# Seed database
./db-manager db seed
```

---

## Success Criteria

- [ ] Tool works on Linux, macOS, and Windows
- [ ] Supports PostgreSQL, MySQL, and SQLite
- [ ] All commands function as specified
- [ ] Tests pass with >80% coverage
- [ ] Integration tests work with real databases
- [ ] TUI is intuitive and user-friendly
- [ ] Error messages are clear and helpful
- [ ] Tool can be packaged as a single binary
- [ ] Documentation is comprehensive
