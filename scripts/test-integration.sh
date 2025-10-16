#!/bin/bash

# Integration test runner script
# This script runs integration tests that require a database connection

echo "🧪 Running integration tests..."

# Load environment variables from .env file if it exists
if [ -f ".env" ]; then
    echo "📄 Loading environment variables from .env file..."
    export $(grep -v '^#' .env | xargs)
fi

# Set default test database URL if not provided
if [ -z "$DATABASE_TEST_URL" ]; then
    echo "⚠️  DATABASE_TEST_URL not set in .env file or environment."
    echo "   Please set DATABASE_TEST_URL in your .env file or export it:"
    exit 1
fi

echo "📡 Using database: $DATABASE_TEST_URL"

# Run integration tests from test/integration directory
echo "🚀 Executing integration tests..."
go test -v ./test/integration -count=1

echo "✅ Integration tests completed!"