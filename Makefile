# Pismo Financial API - Docker Commands

.PHONY: help build up down test logs clean

# Default target
help:
	@echo "Available commands:"
	@echo "  make build     - Build Docker images"
	@echo "  make up        - Start the application with Docker Compose"
	@echo "  make down      - Stop the application"
	@echo "  make test      - Run integration tests in Docker"
	@echo "  make logs      - Show application logs"
	@echo "  make clean     - Remove containers and volumes"
	@echo "  make rebuild   - Clean build and start"

# Build Docker images
build:
	@echo "🔨 Building Docker images..."
	docker-compose build

# Start the application
up:
	@echo "🚀 Starting Pismo Financial API..."
	docker-compose up -d
	@echo "✅ API running at http://localhost:4500"
	@echo "📖 Swagger docs at http://localhost:4500/swagger/"

# Stop the application
down:
	@echo "🛑 Stopping Pismo Financial API..."
	docker-compose down

# Run integration tests
test:
	@echo "🧪 Running integration tests..."
	docker-compose --profile test up --build pismo-test
	docker-compose --profile test down

# Show logs
logs:
	@echo "📋 Showing application logs..."
	docker-compose logs -f pismo-api

# Clean up everything
clean:
	@echo "🧹 Cleaning up Docker resources..."
	docker-compose down -v
	docker system prune -f

# Rebuild everything from scratch
rebuild: clean build up