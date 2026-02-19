# Go Authentication Service

A modern authentication service built with Go, featuring both traditional email/password authentication and OAuth2 social login capabilities. This service provides secure user management, profile handling, and token-based authentication using JWT, with a focus on security and scalability.

## Features

### Authentication
- Email/Password Registration and Login
- JWT Token-based Authentication (Access & Refresh Tokens)
- Email Verification System
- Persistent Session Management
- Password Management (Forget, Reset, and Change Password)

### Social Authentication
- Google OAuth2 Integration
- Social Profile Management
- Automatic Account Linking
- Profile Picture Support

### User Management
- Profile Management (Get/Update)
- Role-based Authorization (User/Admin)
- Admin User Management (List, Get, Update, Delete)

### Security Features
- CORS Protection
- Input Validation (v10 Validator)
- Secure Password Hashing (Bcrypt)
- Rate Limiting & SQL Injection Prevention (GORM)
- Graceful Shutdown Support

## Tech Stack

- **Go** - Core programming language
- **Gin** - Web framework
- **GORM** - ORM library
- **MySQL** - Database
- **JWT** - Token-based authentication
- **OAuth2** - Social authentication (Google)
- **Docker** - Containerization
- **Golang-Migrate** - Database migrations
- **Air** - Live reload for development
- **Swagger** - API Documentation

## Prerequisites

- Go 1.23.6 or higher
- MySQL
- Docker & Docker Compose (optional)
- Google OAuth2 credentials (for social login)

## Environment Setup

Create a `.env` file in the root directory:

```env
# Server
PORT=8080
ENV=development

# Database
DB_HOST=localhost
DB_PORT=3306
DB_USERNAME=root
DB_PASSWORD=your_password
DB_DATABASE=auth_db

# JWT
JWT_EMAIL_VERIFY_SECRET=your_email_verify_secret
JWT_EMAIL_VERIFY_EXPIRES_IN=3000
JWT_ACCESS_TOKEN_SECRET=your_access_token_secret
JWT_ACCESS_TOKEN_EXPIRES_IN=180
JWT_REFRESH_TOKEN_SECRET=your_refresh_token_secret
JWT_REFRESH_TOKEN_EXPIRES_IN=600

# Email
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your_email@gmail.com
SMTP_PASSWORD=your_app_password

# Google OAuth
GOOGLE_CLIENT_ID=your_client_id
GOOGLE_CLIENT_SECRET=your_client_secret
GOOGLE_REDIRECT_URL=http://localhost:8080/api/v1/auth/google/callback
```

## Quick Start

### Using Make Commands

The project uses a `Makefile` to simplify common development tasks.

#### Development & Build
- `make all` - Build the application and run tests.
- `make build` - Build the application binary (`main.exe`).
- `make run` - Run the application directly.
- `make watch` - Start the application with live reload using `air`.
- `make clean` - Remove the compiled binary.

#### Testing
- `make test` - Run all unit tests.
- `make itest` - Run integration tests (specifically for the database layer).

#### Database & Migrations
- `make db-create` - Create the database if it doesn't exist (requires MySQL CLI).
- `make migrate-install` - Install the `golang-migrate` tool.
- `make migrate-up` - Run all pending migrations.
- `make migrate-down` - Revert the last migration step.
- `make migrate-reset` - Revert all migrations and run them again from scratch.
- `make seed` - Populate the database with initial seed data.

#### Docker
- `make docker-run` - Start the database and application using Docker Compose.
- `make docker-down` - Stop and remove Docker containers.

#### Documentation
- `make swagger` - Generate/update Swagger API documentation.

## API Documentation

### Swagger
Generate and view Swagger documentation:
1. Run `make swagger` to update docs.
2. Start the server.
3. Visit `http://localhost:8080/swagger/index.html`.

### Endpoints

#### Authentication
- `POST /api/v1/auth/signup` - Register new user
- `PUT /api/v1/auth/verify-email/:token` - Verify email
- `POST /api/v1/auth/signin` - User login
- `GET /api/v1/auth/update-token` - Refresh access token
- `POST /api/v1/auth/signout` - User logout
- `GET /api/v1/auth/user` - Get current authenticated user details
- `POST /api/v1/auth/forget-password` - Request password reset
- `POST /api/v1/auth/reset-password` - Reset password with token
- `POST /api/v1/auth/change-password` - Change password (authenticated)

#### Social Authentication
- `GET /api/v1/auth/google/signin` - Initiate Google OAuth
- `GET /api/v1/auth/google/callback` - Google OAuth callback

#### User Management (Self)
- `GET /api/v1/user/profile` - Get user profile
- `PUT /api/v1/user/profile` - Update user profile

#### Admin User Management
- `GET /api/v1/user/` - List all users (Admin only)
- `GET /api/v1/user/:id` - Get specific user (Admin only)
- `PUT /api/v1/user/:id` - Update user details (Admin only)
- `DELETE /api/v1/user/:id` - Delete user (Admin only)

## Project Structure

```
.
├── cmd/
│   ├── api/                # Application entry point
│   └── seed/               # Database seeder
├── db/
│   └── migrations/         # SQL migration files
├── internal/
│   ├── config/            # Configuration management
│   ├── database/          # Database connection & migrations
│   ├── domain/            # Domain-specific errors & logic
│   ├── handler/           # HTTP request handlers
│   ├── helper/            # Utility functions (Email, Random strings)
│   ├── logger/            # Zap logger configuration
│   ├── middleware/        # JWT, Logger, Validator, etc.
│   ├── model/             # GORM models & relationships
│   ├── oauth/             # Google OAuth2 integration
│   ├── repository/        # Data access layer (MySQL)
│   ├── response/          # API response wrappers
│   ├── server/            # Server setup & routes
│   ├── service/           # Business logic layer
│   ├── types/             # Common data types & DTOs
│   └── validation/        # Request payload validation
├── .env                   # Environment variables
└── Makefile              # Task runner
```

### Package Descriptions

- **handler**: Implements the transport layer (HTTP) and maps requests to services.
- **service**: Contains the core business logic of the application.
- **repository**: Handles data persistence and retrieval from the database.
- **model**: Defines database schemas and entity relationships using GORM.
- **domain**: Defines domain-level shared logic and custom error types.
- **middleware**: Provides cross-cutting concerns like authentication, logging, and validation.
- **server**: Configures the Gin engine and defines API routing.
- **database**: Manages the lifecycle of the database connection.
- **config**: Loads and provides access to application configuration.
- **oauth**: Manages third-party authentication flows.
- **types**: Contains shared structures like API filters and common DTOs.
- **helper**: Provides reusable utility functions (e.g., email sending, UUID generation).

## License

This project is licensed under the MIT License.
