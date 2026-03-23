# Database Setup - Quick Start

This document provides a quick start guide for setting up the database for task 1.3.

## What Was Implemented

✅ PostgreSQL database schema for `saved_locations` table
✅ Optional `api_cache` table for external API caching  
✅ Database migration system with automatic tracking
✅ Database connection configuration in Go backend
✅ Environment variable management

## Files Created

```
backend/
├── database/
│   ├── db.go                    # Database connection and configuration
│   ├── migrate.go               # Migration runner
│   ├── db_test.go               # Unit tests
│   ├── README.md                # Comprehensive documentation
│   ├── SETUP.md                 # This file
│   └── migrations/
│       ├── 001_create_saved_locations.sql
│       └── 002_create_api_cache.sql
├── scripts/
│   └── setup_db.sh              # Database setup script
└── .env.example                 # Environment variables template
```

## Quick Setup (3 Steps)

### Step 1: Install PostgreSQL

**macOS:**
```bash
brew install postgresql@15
brew services start postgresql@15
```

**Ubuntu/Debian:**
```bash
sudo apt install postgresql postgresql-contrib
sudo systemctl start postgresql
```

### Step 2: Create Database

```bash
# Run the setup script
./backend/scripts/setup_db.sh

# Or manually:
psql -U postgres -c "CREATE DATABASE stratos_power;"
```

### Step 3: Configure Environment

```bash
# Copy environment template
cp backend/.env.example backend/.env

# Edit backend/.env with your database credentials
# Default values work for local development
```

## Running the Server

The server will automatically:
1. Connect to the database
2. Run all pending migrations
3. Start the HTTP server

```bash
go run cmd/server/main.go
```

Expected output:
```
Database connection established successfully
Migration 001_create_saved_locations.sql applied successfully
Migration 002_create_api_cache.sql applied successfully
All migrations completed successfully
Starting Stratos Power API server on :8080
```

## Verify Setup

Test the health endpoint:
```bash
curl http://localhost:8080/health
```

Expected response:
```json
{"status":"ok"}
```

## Database Schema

### saved_locations Table
- Stores user-saved locations with energy estimates
- Uses JSONB for flexible energy data storage
- Indexed on coordinates and creation date

### api_cache Table (Optional)
- Caches external API responses
- Reduces API calls and improves performance
- Automatic expiration based on TTL

## Migration System

Migrations are:
- ✅ Automatically tracked in `schema_migrations` table
- ✅ Idempotent (safe to run multiple times)
- ✅ Executed in alphabetical order
- ✅ Transactional (rollback on failure)

## Environment Variables

Key database configuration variables:

```env
DB_HOST=localhost          # Database host
DB_PORT=5432              # PostgreSQL port
DB_USER=postgres          # Database user
DB_PASSWORD=              # Database password
DB_NAME=stratos_power     # Database name
DB_SSLMODE=disable        # SSL mode (disable for local dev)
```

## Troubleshooting

**"connection refused"**
- Ensure PostgreSQL is running: `pg_isready`

**"database does not exist"**
- Run: `psql -U postgres -c "CREATE DATABASE stratos_power;"`

**"password authentication failed"**
- Check credentials in `backend/.env`

## Next Steps

After completing this task:
1. ✅ Database schema is ready
2. ✅ Migration system is configured
3. ✅ Connection pooling is set up
4. → Ready for Task 2.1: Implement Go data models

## Testing

Run database package tests:
```bash
go test ./backend/database -v
```

## Production Considerations

For production deployment:
- Use `DB_SSLMODE=require`
- Create dedicated database user
- Enable connection pooling (already configured)
- Set up regular backups
- Monitor connection pool metrics

See `backend/database/README.md` for detailed production setup.
