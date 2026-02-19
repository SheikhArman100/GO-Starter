# Simple Makefile for a Go project
-include .env
export

# Build the application
all: build test

build:
	@echo "Building..."
	
	
	@go build -o main.exe cmd/api/main.go

# Run the application
run:
	@go run cmd/api/main.go
# Create DB container
docker-run:
	@docker compose up --build

# Shutdown DB container
docker-down:
	@docker compose down

# Test the application
test:
	@echo "Testing..."
	@go test ./... -v
# Integrations Tests for the application
itest:
	@echo "Running integration tests..."
	@go test ./internal/database -v

# Clean the binary
clean:
	@echo "Cleaning..."
	@rm -f main.exe

# Migration commands
MIGRATE_PATH = db/migrations
DATABASE_URL = "mysql://$(DB_USERNAME):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_DATABASE)"

# Install migrate tool if not present
migrate-install:
	@go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Create database if it doesn't exist (using MySQL CLI)
db-create:
	@echo "Creating database $(DB_DATABASE) if it doesn't exist..."
	@mysql -h $(DB_HOST) -P $(DB_PORT) -u $(DB_USERNAME) -p$(DB_PASSWORD) -e "CREATE DATABASE IF NOT EXISTS \`$(DB_DATABASE)\`;"

# Run migrations up
migrate-up:
	@echo "Running migrations up..."
	@migrate -path $(MIGRATE_PATH) -database $(DATABASE_URL) up

# Run migrations down (reverts only the last step)
migrate-down:
	@echo "Running migrations down..."
	@migrate -path $(MIGRATE_PATH) -database $(DATABASE_URL) down 1

# Reset migrations (reverts ALL and runs ALL again)
migrate-reset:
	@echo "Reverting all migrations..."
	@migrate -path $(MIGRATE_PATH) -database $(DATABASE_URL) down -all
	@echo "Running all migrations up..."
	@migrate -path $(MIGRATE_PATH) -database $(DATABASE_URL) up

# Swagger generation
swagger:
	@echo "Generating Swagger documentation..."
	@swag init -g main.go -d cmd/api,internal/handler,internal/model,internal/response,internal/server --parseDependency --parseInternal --parseDepth 2

# Live Reload
watch:
	@powershell -ExecutionPolicy Bypass -Command "if (Get-Command air -ErrorAction SilentlyContinue) { \
		air; \
		Write-Output 'Watching...'; \
	} else { \
		Write-Output 'Installing air...'; \
		go install github.com/air-verse/air@latest; \
		air; \
		Write-Output 'Watching...'; \
	}"

# Seeding
seed:
	@echo "Seeding database..."
	@go run cmd/seed/main.go

.PHONY: all build run test clean watch docker-run docker-down itest migrate-up migrate-down migrate-reset db-create migrate-install seed
