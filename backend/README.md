# onrun backend

HTTP API for the onrun workflow automation platform. Built with Go, Gin and
PostgreSQL (pgx).

## Requirements

- Go 1.26+
- PostgreSQL 16+
- [`air`](https://github.com/air-verse/air) for live reload (optional)
- [`goose`](https://github.com/pressly/goose) for migrations
- [`sqlc`](https://sqlc.dev) for typed queries (optional)
- [`golangci-lint`](https://golangci-lint.run) for linting

## Getting started

```bash
cp .env.example .env      # fill in the database url and jwt secrets
go mod download
go run ./cmd/api          # or: air -c .air.toml
```

The API listens on `PORT` (default `6060`) and refuses to start when a required
environment variable is missing, so a misconfigured deployment fails fast.

## Environment variables

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `PORT` | no | `6060` | HTTP listen port |
| `APP_ENV` | no | `development` | Switches the logger between text and JSON output |
| `DATABASE_URL` | yes | – | PostgreSQL connection string |
| `JWT_ACCESS_SECRET` | yes | – | Signing key for access tokens |
| `JWT_REFRESH_SECRET` | yes | – | Signing key for refresh tokens |
| `CORS_ALLOWED_ORIGINS` | no | empty | Comma separated allowlist; empty allows every origin |

## Endpoints

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/health` | Liveness probe including a database ping |
| `GET` | `/api/v1/ping` | Cheap round-trip check for the versioned API |

See [docs/api.md](../docs/api.md) for payload details.

## Project layout

```
backend/
├── cmd/api/              # application entrypoint
├── internal/config/      # environment loading
├── internal/db/          # connection pool + migrations + queries
├── internal/logger/      # slog bootstrap
└── internal/server/      # router, middleware and handlers
```

## Make targets

```bash
make dev          # run with air live reload
make build        # compile to ./tmp/main.exe
make test         # run the test suite
make lint         # golangci-lint
make migrate-up   # apply migrations with goose
```

## Testing

```bash
go test ./...
go test -race -cover ./...
```

Handler and middleware tests use `httptest` and never require a live database.
