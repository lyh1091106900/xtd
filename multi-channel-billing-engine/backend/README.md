# Backend

This directory contains the Go-based backend for the multi-channel dynamic billing engine management system.

## Tech Stack

- Go (Golang)
- Gin (for HTTP server)
- GORM (for database ORM)
- PostgreSQL (database)
- Swagger (for API documentation)
- Docker (for containerization)

## Directory Structure

- `cmd/` - Entry points for the application
- `internal/` - Application-specific packages
  - `handlers/` - HTTP handlers
  - `services/` - Business logic
  - `models/` - Database models
  - `repositories/` - Data access layer
- `config/` - Configuration files
- `docs/` - API documentation
- `scripts/` - Helper scripts
- `migrations/` - Database migration files
- `tests/` - Contains unit, integration, and end-to-end tests

## Scripts

- `go run main.go` - Start the development server

  - **Linux/Mac/Git Bash**:

    ```bash
    # Development
    APP_ENV=development DEV_DATABASE_DSN="host=localhost user=postgres password=postgres dbname=billing port=5432 sslmode=disable" go run main.go

    # Production
    APP_ENV=production PROD_DATABASE_DSN="host=prod_host user=prod_user password=prod_pass dbname=prod_billing port=5432 sslmode=disable" go run main.go
    ```

  - **Windows (PowerShell)**:

    ```powershell
    # Development
    $env:APP_ENV="development"; $env:DEV_DATABASE_DSN="host=localhost user=postgres password=postgres dbname=billing port=5432 sslmode=disable"; go run main.go

    # Production
    $env:APP_ENV="production"; $env:PROD_DATABASE_DSN="host=prod_host user=prod_user password=prod_pass dbname=prod_billing port=5432 sslmode=disable"; go run main.go
    ```

- `go test ./...` - Run tests
- `go build` - Build the application
- `docker-compose up` - Start the application with Docker

## Tests

This directory contains test cases for the Go backend.

### Testing Framework

- **Go Testing**: Built-in testing framework in Go
- **Testify**: For assertions and mocking

### Running Tests

- `go test ./...` - Run all tests
- `go test -v ./...` - Run tests with verbose output

### Directory Structure

- `unit/` - Unit tests
- `integration/` - Integration tests
- `e2e/` - End-to-end tests (if applicable)
