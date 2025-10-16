# Pismo Financial API - Docker Commands

.PHONY: help build up down test logs clean

# Use modern docker compose (built into Docker Desktop)
DOCKER_COMPOSE := docker compose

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
	@echo "  make simple    - Start with simplified compose file"

# Build Docker images
build:
	@echo "🔨 Building Docker images..."
	$(DOCKER_COMPOSE) build

# Start the application
up:
	@echo "🚀 Starting Pismo Financial API..."
	$(DOCKER_COMPOSE) up -d
	@echo "✅ API running at http://localhost:4501"
	@echo "📖 Swagger docs at http://localhost:4501/swagger/"

# Start with simplified compose file
simple:
	@echo "🚀 Starting with simplified configuration..."
	$(DOCKER_COMPOSE) -f docker-compose.simple.yml up -d
	@echo "✅ API running at http://localhost:4501"

# Stop the application
down:
	@echo "🛑 Stopping Pismo Financial API..."
	$(DOCKER_COMPOSE) down

# Run integration tests
test:
	@echo "🧪 Running integration tests..."
	$(DOCKER_COMPOSE) --profile test up --build pismo-test
	$(DOCKER_COMPOSE) --profile test down

# Show logs
logs:
	@echo "📋 Showing application logs..."
	$(DOCKER_COMPOSE) logs -f pismo-api

# Clean up everything
clean:
	@echo "🧹 Cleaning up Docker resources..."
	$(DOCKER_COMPOSE) down -v
	docker system prune -f

# Rebuild everything from scratch
rebuild: clean build up