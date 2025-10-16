# Pismo Financial API

A simple financial API built with Go for managing accounts and transactions.

## 🚀 Features

- **Account Management**: Create and retrieve customer accounts
- **Transaction Processing**: Record and manage financial transactions
- **Data Validation**: Ensures data integrity with proper validation
- **OpenAPI Documentation**: Interactive API documentation with Swagger
- **Comprehensive Testing**: Unit and integration tests included

## 📋 Prerequisites

- Go 1.19 or later (for local development)
- PostgreSQL database (for local development) 
- Git
- **Docker & Docker Compose** (recommended - see Docker setup below)

## � Quick Start with Docker (Recommended)

### Run with Docker Compose
```bash
# Clone the repository
git clone https://github.com/lakeside763/pismo-financial
cd pismo-financial

# Start the application (includes database setup and migrations)
make up
# or
docker-compose up -d

# The API will be available at:
# http://localhost:5400
# Swagger docs: http://localhost:5400/swagger/index.html#/
```

### Docker Commands
```bash
make build     # Build Docker images
make up        # Start the application  
make down      # Stop the application
make test      # Run integration tests in Docker
make logs      # Show application logs
make clean     # Remove containers and volumes
make rebuild   # Clean rebuild and start
```

## 🛠️ Local Development Setup

### 2. Install dependencies
```bash
go mod download
```

### 3. Database Setup
```bash
# Create databases
createdb pismo_db
createdb pismo_db_test

# Run migrations
./scripts/migrate.sh up
```

### 4. Environment Configuration
```bash
# Copy environment template
cp .env.example .env

# Edit .env with your database credentials
DATABASE_URL=
DATABASE_TEST_URL=
PORT=5400
ENV=development
```

## 🏃 Running the Application

### With Docker (Recommended)
```bash
# Start everything with one command
make up

# Check logs
make logs

# Stop the application
make down
```

### Local Development Mode
```bash
go run cmd/main.go
```

### Core Endpoints

#### Accounts
- **POST** `/accounts` - Create a new account
- **GET** `/accounts/{accountId}` - Get account by ID

#### Transactions  
- **POST** `/transactions` - Create a new transaction

### Example Requests

#### Create Account
```bash
curl -X POST http://localhost:5400/accounts \
  -H "Content-Type: application/json" \
  -d '{"document_number": "12345678901"}'
```

#### Create Transaction
```bash
curl -X POST http://localhost:5400/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": 1,
    "operation_type_id": 1,
    "amount": 123.45
  }'
```

## 🧪 Testing

### Docker Testing (Recommended)
```bash
# Run integration tests in Docker
make test

# Or manually
docker-compose --profile test up --build pismo-test
```

### Local Testing
```bash
# Run all tests
go test ./... -v

# Unit tests only
go test ./internal/service -v

# Integration tests only
./scripts/test-integration.sh
```

### Test Coverage
```bash
go test ./... -cover
```

## 🏗️ Project Structure

```
pismo/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── handler/                # HTTP handlers
│   ├── service/                # Business logic
│   ├── repository/             # Data access layer
│   ├── model/                  # Data models
│   ├── route/                  # Route definitions
│   └── infra/
│       ├── db/                 # Database connection
│       └── migrations/         # Database migrations
├── pkg/
│   ├── config/                 # Configuration management
│   └── util/                   # Utility functions
├── test/
│   └── integration/            # Integration tests
├── scripts/                    # Utility scripts
├── tools/                      # Database migration tools
├── openapi.yaml               # API specification
├── .env.example               # Environment template
└── README.md                  # This file
```

## 💾 Database Schema

### Tables
- **accounts**: Customer account information
- **operation_types**: Transaction types (debit/credit)
- **transactions**: Financial transaction records

### Operation Types
| ID | Description | Type |
|----|-------------|------|
| 1  | Normal Purchase | Debit |
| 2  | Purchase with installments | Debit |
| 3  | Withdrawal | Debit |
| 4  | Credit Voucher | Credit |

## 🔧 Configuration

Environment variables:
- `DATABASE_URL`: Main database connection string
- `DATABASE_TEST_URL`: Test database connection string  
- `PORT`: Server port (default: 5400)
- `ENV`: Environment (development/production)

## 📝 Validation Rules

### Document Number
- Must be exactly 11 digits
- Cannot contain letters or special characters

### Account ID
- Must be a positive integer

### Transaction Amount
- Must be a positive number
- Supports up to 2 decimal places


