# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Start PostgreSQL (required before running the app)
docker-compose up -d

# Run the application
go run cmd/api/main.go

# Download/tidy dependencies
go mod download
go mod tidy

# Regenerate sqlc type-safe database code after changing SQL files
sqlc generate

# Run tests
go test ./...

# Run a single test
go test ./internal/service/v1/... -run TestFunctionName -v
```

## Architecture

Layered clean architecture: **Handler → Service → Repository → SQLc → PostgreSQL**

```
HTTP Request
  → Middleware (Rate Limit → Trace → Logger → Recovery → API Key → Auth)
  → Gin Router
  → Handler (parse/validate request)
  → Service (business logic)
  → Repository (DB abstraction interface)
  → SQLc-generated code
  → PostgreSQL
```

**Key directories:**
- `cmd/api/main.go` — entry point; loads config, runs server with graceful shutdown
- `internal/app/` — server setup, middleware wiring, module initialization
- `internal/handler/v1/` — HTTP layer; parses requests, calls service, returns JSON
- `internal/service/v1/` — business logic (password hashing, validation, error mapping)
- `internal/repository/` — interface definitions + PostgreSQL implementations
- `internal/db/sqlc/` — **generated code** (do not edit manually); regenerate with `sqlc generate`
- `internal/db/queries/` — SQL query definitions used by sqlc
- `internal/db/migration/` — SQL schema migrations
- `internal/middleware/` — Gin middleware (rate limiting, tracing, logging, API key auth)
- `internal/dto/v1/` — request/response DTOs with validation tags
- `internal/config/` — env-based config structs and database/Redis initialization
- `pkg/` — standalone packages (logger, pgx utilities)

## Database

- PostgreSQL via `pgxpool` with connection pooling (MaxConns=10, MinConns=5)
- Type-safe queries via [sqlc](https://sqlc.dev/) — SQL lives in `internal/db/queries/`, generated Go in `internal/db/sqlc/`
- Soft delete pattern: `deleted_at` column; permanent delete via `/trash` endpoint
- Redis client is initialized in `internal/config/redis.go` but not yet wired into the app

## API

All routes are under `/api/v1/user` and require `X-API-KEY` header (value from `API_KEY` env var).

| Method | Path | Action |
|--------|------|--------|
| GET | `/api/v1/user` | List users (paginated, searchable) |
| POST | `/api/v1/user` | Create user |
| GET | `/api/v1/user/:uuid` | Get user by UUID |
| GET | `/api/v1/user/soft-deleted` | List soft-deleted users |
| PUT | `/api/v1/user/:uuid` | Update user (partial, COALESCE) |
| DELETE | `/api/v1/user/:uuid` | Soft delete |
| PUT | `/api/v1/user/:uuid/restore` | Restore soft-deleted user |
| DELETE | `/api/v1/user/:uuid/trash` | Permanent delete |

## Configuration

All config is read from `.env` (loaded via `godotenv`). Key variables:

```
API_KEY, APP_ENV, SERVER_PORT
DB_HOST, DB_PORT, DB_NAME, DB_USERNAME, DB_PASSWORD, DB_SSLMODE
RATE_LIMITER_REQUEST_SEC, RATE_LIMITER_REQUEST_BURST
LIMIT_ITEM_PER_PAGE
REDIS_ADDR, REDIS_PORT
```

## Logging

Structured JSON logging via `zerolog` with log rotation (`lumberjack`). Separate log files in `internal/logs/`: `http.log`, `sql.log`, `recovery.log`, `ratelimiter.log`. The logger middleware captures request/response bodies, headers, and timing.

## Adding a New Feature Module

Follow the user module pattern:
1. Add SQL queries in `internal/db/queries/`, run `sqlc generate`
2. Define repository interface in `internal/repository/interfaces.go`
3. Implement repository in `internal/repository/`
4. Define service interface in `internal/service/v1/interfaces.go`
5. Implement service in `internal/service/v1/`
6. Add handler in `internal/handler/v1/`
7. Register routes in `internal/routes/v1/`
8. Wire module in `internal/app/` (see `user_module.go` as reference)
