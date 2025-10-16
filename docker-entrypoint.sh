#!/bin/sh

# Docker entrypoint script for Pismo Financial API
# This script handles database migrations and starts the application

set -e

echo "🐳 Starting Pismo Financial API..."

# Wait for database to be ready
echo "⏳ Waiting for database to be ready..."
until pg_isready -h $DB_HOST -p $DB_PORT -U $DB_USER; do
  echo "Database is unavailable - sleeping"
  sleep 1
done

echo "✅ Database is ready!"

# Function to run migrations
run_migrations() {
    local db_url=$1
    local db_name=$2
    
    echo "🔄 Running migrations for $db_name..."
    
    # Set environment variable for migration tool
    export DATABASE_URL=$db_url
    
    # Run migrations
    ./migrate up
    
    if [ $? -eq 0 ]; then
        echo "✅ Migrations completed successfully for $db_name"
    else
        echo "❌ Migration failed for $db_name"
        exit 1
    fi
}

# Run migrations for main database
if [ ! -z "$DATABASE_URL" ]; then
    run_migrations "$DATABASE_URL" "main database"
fi

# Run migrations for test database (if provided)
if [ ! -z "$DATABASE_TEST_URL" ]; then
    run_migrations "$DATABASE_TEST_URL" "test database"
fi

echo "🚀 Starting application..."

# Start the main application
exec ./main