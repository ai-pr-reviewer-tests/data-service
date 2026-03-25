# Data Service

A Go-based data processing service with REST API, Redis caching, PostgreSQL storage, and a multi-stage processing pipeline.

## Architecture

- `cmd/server/` — Application entry point
- `internal/handler/` — HTTP request handlers
- `internal/processor/` — Data processing pipeline
- `internal/cache/` — Redis caching layer
- `internal/db/` — PostgreSQL data access
- `internal/auth/` — JWT and API key authentication
- `internal/model/` — Domain models
- `pkg/` — Shared utilities

## Running

```bash
export DATABASE_URL="postgres://localhost:5432/dataservice?sslmode=disable"
export REDIS_ADDR="localhost:6379"
export JWT_SECRET="your-secret"
make run
```

## Testing

```bash
make test
```

## API Endpoints

- `GET /health` — Health check
- `GET /api/v1/records` — List records (paginated)
- `GET /api/v1/records/{id}` — Get record by ID
- `POST /api/v1/records` — Create record
- `POST /api/v1/records/{id}/process` — Trigger processing pipeline
