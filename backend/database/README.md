# Database Setup Guide

This guide explains how to set up and configure the PostgreSQL database for the Stratos Power renewable energy estimator.

## Prerequisites

- PostgreSQL 12 or higher installed
- Go 1.21+ installed

## Database Setup

### 1. Install PostgreSQL

**macOS (using Homebrew):**
```bash
brew install postgresql@15
brew services start postgresql@15
```

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install postgresql postgresql-contrib
sudo systemctl start postgresql
```

**Windows:**
Download and install from [PostgreSQL official website](https://www.postgresql.org/download/windows/)

### 2. Create Database

Connect to PostgreSQL and create the database:

```bash
# Connect as postgres user
psql -U postgres

# Create database
CREATE DATABASE stratos_power;

# Create user (optional, for production)
CREATE USER stratos_user WITH PASSWORD 'your_secure_password';
GRANT ALL PRIVILEGES ON DATABASE stratos_power TO stratos_user;

# Exit psql
\q
```

### 3. Configure Environment Variables

Copy the example environment file and update with your database credentials:

```bash
cd backend
cp .env.example .env
```

Edit `.env` and update the database configuration:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password_here
DB_NAME=stratos_power
DB_SSLMODE=disable
```

### 4. Install Go Dependencies

```bash
# From project root
go get github.com/lib/pq
go get github.com/joho/godotenv
```

### 5. Run Migrations

Migrations are automatically run when the server starts. Alternatively, you can run them manually:

```bash
# From project root
go run cmd/server/main.go
```

The migration system will:
- Create the `schema_migrations` table to track applied migrations
- Execute all `.sql` files in `backend/database/migrations/` in alphabetical order
- Skip migrations that have already been applied

## Database Schema

### Tables

#### saved_locations
Stores user-saved locations with complete energy estimate data.

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key, auto-generated |
| name | VARCHAR(255) | User-provided location name |
| latitude | DECIMAL(10,8) | Latitude coordinate (-90 to 90) |
| longitude | DECIMAL(11,8) | Longitude coordinate (-180 to 180) |
| energy_data | JSONB | Complete EnergyEstimate object |
| created_at | TIMESTAMP | Creation timestamp |
| updated_at | TIMESTAMP | Last update timestamp |

**Indexes:**
- `idx_saved_locations_coords` on (latitude, longitude)
- `idx_saved_locations_created` on (created_at DESC)

#### api_cache (optional)
Caches external API responses to minimize API calls.

| Column | Type | Description |
|--------|------|-------------|
| cache_key | VARCHAR(255) | Primary key, unique cache identifier |
| cache_value | JSONB | Cached API response |
| expires_at | TIMESTAMP | Expiration timestamp |
| created_at | TIMESTAMP | Creation timestamp |

**Indexes:**
- `idx_api_cache_expires` on (expires_at)

## Migration Files

Migration files are located in `backend/database/migrations/` and follow the naming convention:

```
001_create_saved_locations.sql
002_create_api_cache.sql
```

### Creating New Migrations

1. Create a new `.sql` file with an incremented number prefix
2. Write your SQL DDL statements
3. Restart the server or run migrations manually

Example:
```sql
-- 003_add_user_preferences.sql
CREATE TABLE IF NOT EXISTS user_preferences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) NOT NULL,
    preferences JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

## Troubleshooting

### Connection Issues

**Error: "connection refused"**
- Ensure PostgreSQL is running: `pg_isready`
- Check if PostgreSQL is listening on the correct port: `psql -U postgres -h localhost -p 5432`

**Error: "password authentication failed"**
- Verify credentials in `.env` file
- Check PostgreSQL authentication settings in `pg_hba.conf`

**Error: "database does not exist"**
- Create the database: `createdb -U postgres stratos_power`

### Migration Issues

**Error: "migration already applied"**
- This is normal - migrations are idempotent and skip already-applied changes

**Error: "syntax error in migration"**
- Check the SQL syntax in the migration file
- Test the SQL manually in psql before adding to migration

### Performance Tuning

For production deployments, consider:

1. **Connection Pooling** (already configured in `db.go`):
   - MaxOpenConns: 25
   - MaxIdleConns: 5

2. **Indexes**: Already created for common query patterns

3. **JSONB Performance**: Use GIN indexes for complex JSONB queries:
   ```sql
   CREATE INDEX idx_energy_data_gin ON saved_locations USING GIN (energy_data);
   ```

## Development vs Production

### Development
- Use `DB_SSLMODE=disable` for local development
- Use default PostgreSQL user

### Production
- Use `DB_SSLMODE=require` for encrypted connections
- Create dedicated database user with limited privileges
- Use connection pooling
- Enable PostgreSQL logging and monitoring
- Regular backups using `pg_dump`

## Backup and Restore

### Backup
```bash
pg_dump -U postgres stratos_power > backup.sql
```

### Restore
```bash
psql -U postgres stratos_power < backup.sql
```

## Testing

For testing, consider using a separate test database:

```bash
createdb -U postgres stratos_power_test
```

Update test configuration to use `stratos_power_test` database.
