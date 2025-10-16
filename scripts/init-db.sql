-- Initialize databases for Pismo Financial API
-- This script runs when PostgreSQL container starts

-- Create main database
CREATE DATABASE pismo_db;

-- Create test database  
CREATE DATABASE pismo_db_test;

-- Grant permissions (optional, for more granular control)
GRANT ALL PRIVILEGES ON DATABASE pismo_db TO postgres;
GRANT ALL PRIVILEGES ON DATABASE pismo_db_test TO postgres;