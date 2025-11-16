# DB Manager

A cross-platform database migration and seeding tool written in Go. Works with PostgreSQL, MySQL, and SQLite, and can be used in any project regardless of the programming language.

## Features

- 🗄️ **Multi-database support**: PostgreSQL, MySQL, and SQLite
- 🎨 **Interactive TUI**: Beautiful terminal UI for initialization
- 📦 **Language agnostic**: Works with any project, not just Go
- 🔄 **Migration tracking**: Tracks executed migrations and seeders
- ⚡ **Fast and lightweight**: Single binary, no dependencies
- 🛡️ **Transaction safety**: All migrations run in transactions
- 🔧 **Flexible configuration**: Use environment variables or direct credentials

## Installation

### From Source

```bash
git clone https://github.com/yourusername/db-manager.git
cd db-manager
make build
# Binary will be in build/db-manager
```

### Build for All Platforms

```bash
make build-all
```

## Quick Start

### 1. Initialize

```bash
./db-manager init
```

This will launch an interactive TUI to configure your database connection.

### 2. Create a Migration

```bash
./db-manager create migration --name "create_users_table"
```

Or using the short flag:

```bash
./db-manager create migration -n "create_users_table"
```

This creates two files:
- `db-management/migrations/{timestamp}_create_users_table.up.sql`
- `db-management/migrations/{timestamp}_create_users_table.down.sql`

### 3. Write Your Migration

Edit the `.up.sql` file with your migration SQL:

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

Edit the `.down.sql` file with the rollback SQL:

```sql
DROP TABLE users;
```

### 4. Run Migrations

```bash
# Run all pending migrations
./db-manager migrate

# Run a specific migration
./db-manager migrate --name "create_users_table"

# Run migrations in a range
./db-manager migrate --from "create_users_table" --to "add_email_column"

# Force re-run already executed migrations
./db-manager migrate --force-remigrate --name "create_users_table"
```

### 5. Create and Run Seeders

```bash
# Create a seeder
./db-manager create seeder --name "initial_users"
# Or: ./db-manager create seeder -n "initial_users"

# Edit db-management/seeders/{timestamp}_initial_users.sql
# Then run it
./db-manager seed

# Run a specific seeder
./db-manager seed --name "initial_users"

# Run seeders in a range
./db-manager seed --from "initial_users" --to "more_users"
```

## Commands

### Initialize

```bash
db-manager init
```

Initializes the database configuration using an interactive TUI. Creates the `db-management/` directory structure.

### Create Migration

```bash
db-manager create migration --name "migration_name"
# Or: db-manager create migration -n "migration_name"
```

Creates a new migration with up and down SQL files.

**Example:**
```bash
db-manager create migration --name "create_users_table"
# Creates: 20251116150405_create_users_table.up.sql
#         20251116150405_create_users_table.down.sql
```

### Create Seeder

```bash
db-manager create seeder --name "seeder_name"
# Or: db-manager create seeder -n "seeder_name"
```

Creates a new seeder SQL file.

**Example:**
```bash
db-manager create seeder --name "initial_users"
# Creates: 20251116150405_initial_users.sql
```

### Migrate

```bash
# Run all pending migrations
db-manager migrate

# Run specific migration (by name pattern)
db-manager migrate --name "create_users_table"

# Run migrations in range
db-manager migrate --from "create_users_table" --to "add_email_column"

# Force re-run already executed migrations
db-manager migrate --force-remigrate --name "create_users_table"

# Combine flags
db-manager migrate --from "create_users_table" --to "add_phone_column" --force-remigrate
```

**Note:** The `--name`, `--from`, and `--to` flags match against migration file names. You can use the full filename or just a portion that uniquely identifies the migration.

### Undo Migration

```bash
# Undo all executed migrations (in reverse order)
db-manager migration undo

# Undo specific migration (by name pattern)
db-manager migration undo --name "add_email_column"

# Undo migrations in range
db-manager migration undo --from "create_users_table" --to "add_email_column"

# Undo from a specific migration to the latest
db-manager migration undo --from "create_users_table"
```

**Note:** Undo operations revert migrations in reverse chronological order (newest first). The `--from` and `--to` flags work with migration names and will revert all migrations in that range.

### Seed

```bash
# Run all pending seeders
db-manager seed

# Run specific seeder (by name pattern)
db-manager seed --name "initial_users"

# Run seeders in range
db-manager seed --from "initial_users" --to "more_users"

# Run from a specific seeder to the latest
db-manager seed --from "initial_users"
```

## Configuration

Configuration is stored in `db-management/config.json`. The tool supports two modes:

### Environment Variables Mode

Reads credentials from environment variables. You specify which environment variables to use for each credential.

### Direct Credentials Mode

Enter credentials directly in the configuration file.

### Configuration File Format

```json
{
  "dialect": "postgres",
  "use_env": true,
  "env_mapping": {
    "DB_HOST": "DB_HOST",
    "DB_PORT": "DB_PORT",
    "DB_USER": "DB_USER",
    "DB_PASSWORD": "DB_PASSWORD",
    "DB_NAME": "DB_NAME",
    "DB_SSLMODE": "DB_SSLMODE"
  }
}
```

Or with direct credentials:

```json
{
  "dialect": "postgres",
  "use_env": false,
  "direct_credentials": {
    "host": "localhost",
    "port": "5432",
    "user": "myuser",
    "password": "mypassword",
    "dbname": "mydb",
    "sslmode": "disable"
  }
}
```

## Command Reference

| Command | Description | Required Flags | Optional Flags |
|---------|-------------|----------------|----------------|
| `init` | Initialize database configuration | None | None |
| `create migration` | Create new migration files | `--name` or `-n` | None |
| `create seeder` | Create new seeder file | `--name` or `-n` | None |
| `migrate` | Run migrations | None | `--name`, `--from`, `--to`, `--force-remigrate` |
| `migration undo` | Revert migrations | None | `--name`, `--from`, `--to` |
| `seed` | Run seeders | None | `--name`, `--from`, `--to` |

### Flag Details

- **`--name` / `-n`**: Match migrations/seeders by name pattern (partial match supported)
  - Example: `--name "create_users"` matches `20251116150405_create_users_table.up.sql`
  
- **`--from`**: Start from this migration/seeder (inclusive)
  - Example: `--from "create_users_table"` starts from that migration
  
- **`--to`**: End at this migration/seeder (inclusive)
  - Example: `--to "add_email_column"` ends at that migration
  
- **`--force-remigrate`**: Re-execute already completed migrations (migrate command only)
  - Use with `--name` to re-run a specific migration

## Migration File Format

Migrations are named with the pattern: `{timestamp}_{name}.{direction}.sql`

- Timestamp format: `YYYYMMDDHHMMSS` (e.g., `20251116150405`)
- Direction: `up` or `down`
- Example: `20251116150405_create_users_table.up.sql`

## Seeder File Format

Seeders are named with the pattern: `{timestamp}_{name}.sql`

- Timestamp format: `YYYYMMDDHHMMSS`
- Example: `20251116150405_initial_users.sql`

## Project Structure

After initialization, your project will have:

```
your-project/
├── db-management/
│   ├── config.json
│   ├── migrations/
│   │   ├── 20240316150405_create_users_table.up.sql
│   │   └── 20240316150405_create_users_table.down.sql
│   └── seeders/
│       └── 20240316150405_initial_users.sql
└── ...
```

## Complete Usage Examples

### Basic Workflow

```bash
# 1. Initialize (first time only)
./db-manager init

# 2. Create a migration
./db-manager create migration -n "create_users_table"

# 3. Edit the migration files in db-management/migrations/

# 4. Run migrations
./db-manager migrate

# 5. Create and run seeders
./db-manager create seeder -n "initial_users"
# Edit db-management/seeders/..._initial_users.sql
./db-manager seed
```

### Advanced Migration Scenarios

```bash
# Run only a specific migration
./db-manager migrate --name "add_email_column"

# Run migrations in a specific range
./db-manager migrate --from "create_users" --to "add_phone"

# Re-run a migration that was already executed
./db-manager migrate --force-remigrate --name "create_users"

# Undo the last migration
./db-manager migration undo

# Undo a specific migration
./db-manager migration undo --name "add_phone"

# Undo multiple migrations in range
./db-manager migration undo --from "create_users" --to "add_email"
```

### Advanced Seeder Scenarios

```bash
# Run only a specific seeder
./db-manager seed --name "initial_users"

# Run seeders in a range
./db-manager seed --from "initial_users" --to "more_users"

# Run all seeders from a specific one to the end
./db-manager seed --from "initial_users"
```

## Development

### Running Tests

```bash
# Unit tests
make test

# Integration tests (requires Docker)
make test-integration
```

### Building

```bash
# Build for current platform
make build

# Build for all platforms
make build-all
```

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

