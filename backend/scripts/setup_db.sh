#!/bin/bash

# Database setup script for Stratos Power
# This script creates the PostgreSQL database and user

set -e

# Default values
DB_NAME="${DB_NAME:-stratos_power}"
DB_USER="${DB_USER:-postgres}"
DB_PASSWORD="${DB_PASSWORD:-}"

echo "Setting up Stratos Power database..."

# Check if PostgreSQL is running
if ! pg_isready -q; then
    echo "Error: PostgreSQL is not running. Please start PostgreSQL first."
    exit 1
fi

# Create database
echo "Creating database: $DB_NAME"
psql -U "$DB_USER" -c "CREATE DATABASE $DB_NAME;" 2>/dev/null || echo "Database $DB_NAME already exists"

# Optional: Create dedicated user (uncomment if needed)
# echo "Creating user: stratos_user"
# psql -U "$DB_USER" -c "CREATE USER stratos_user WITH PASSWORD 'your_secure_password';" 2>/dev/null || echo "User already exists"
# psql -U "$DB_USER" -c "GRANT ALL PRIVILEGES ON DATABASE $DB_NAME TO stratos_user;"

echo "Database setup complete!"
echo ""
echo "Next steps:"
echo "1. Copy backend/.env.example to backend/.env"
echo "2. Update database credentials in backend/.env"
echo "3. Run 'go run cmd/server/main.go' to start the server and apply migrations"
