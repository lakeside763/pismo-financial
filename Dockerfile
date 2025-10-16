# Build stage
FROM golang:1.21-alpine AS builder

# Install git and ca-certificates (needed for go modules)
RUN apk add --no-cache git ca-certificates

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main cmd/main.go

# Runtime stage
FROM alpine:latest

# Install ca-certificates for HTTPS calls and postgresql-client for migrations
RUN apk --no-cache add ca-certificates postgresql-client

# Install golang-migrate
RUN apk add --no-cache curl && \
    curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz | tar xvz && \
    mv migrate /usr/local/bin/migrate && \
    chmod +x /usr/local/bin/migrate

WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/main .

# Copy OpenAPI specification
COPY openapi.yaml ./

# Copy migration files
COPY internal/infra/migrations/ ./migrations/

# Copy scripts
COPY scripts/ ./scripts/

# Make scripts executable
RUN chmod +x ./scripts/*.sh

# Expose port
EXPOSE 4500

# Add startup script
COPY docker-entrypoint.sh ./
RUN chmod +x docker-entrypoint.sh

# Use the startup script as entrypoint
ENTRYPOINT ["./docker-entrypoint.sh"]