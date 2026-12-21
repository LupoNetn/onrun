# onrun

A durable workflow orchestration engine in progress: a Go API backed by
PostgreSQL, with the data model for workflows, runs, step execution logs, and
API keys already migrated, authentication implemented, and the execution engine
itself still to come.

> Status: early build. Auth, health checks, config, and the database schema are
> real; workflow CRUD and run execution are not implemented yet, and the
> `frontend/` app is still the untouched create-next-app starter.

## Overview

The idea: users define workflows made of steps; onrun executes them durably,
recording every run and step execution so progress survives restarts and can be
inspected after the fact. The repository is laid out as a monorepo:

- `backend/` — Go service (Gin + pgx + sqlc + goose migrations)
- `frontend/` — Next.js starter, not yet built out
- `docs/` — [architecture notes](docs/architecture.md) and an
  [API reference](docs/api.md) (note: parts predate the auth implementation;
  this README reflects the code)

## What's implemented

- **Authentication** (`backend/internal/auth/`): register, login, refresh, and
  `GET /me`, with bcrypt password hashing, JWT access/refresh tokens
  (`backend/internal/jwt/`), request validation, and end-to-end auth tests
- **Health and ping endpoints**, including a database ping with a 2-second
  budget on `/health`
- **Configuration** (`backend/internal/config/`): environment loading with
  defaults and fail-fast validation of required variables, unit-tested
- **Database schema** (goose migrations in `backend/internal/db/migrations/`):
  `users`, `workflows`, `workflow_runs` (with a run-status enum),
  `step_execution_logs` (step type/status enums), and `api_keys` (scope enum)
- **Typed queries** via sqlc (`backend/sqlc.yaml`,
  `backend/internal/db/queries/`, generated code in `internal/db/generated/`)
- **Graceful shutdown** on SIGINT/SIGTERM with a 10-second grace period, and
  HTTP server timeouts on read/write/idle
- **CI** (`.github/workflows/backend.yml`): gofmt check, `go vet`, build, and
  `go test -race` with coverage upload on backend changes

## Architecture

```mermaid
flowchart LR
    Client[API client] --> Gin[Gin router<br/>internal/server]
    Gin --> Health[GET /health<br/>DB ping]
    Gin --> Ping[GET /api/v1/ping]
    Gin --> Auth[internal/auth<br/>register / login / refresh / me]
    Auth --> JWT[internal/jwt<br/>access + refresh tokens]
    Auth --> Queries[sqlc generated queries<br/>internal/db/generated]
    Queries --> Pool[pgx pool<br/>internal/db]
    Pool --> PG[(PostgreSQL<br/>users, workflows, runs,<br/>step logs, api_keys)]
    Config[internal/config<br/>env loading + validation] --> Gin
    Main[cmd/api/main.go<br/>wiring only] --> Config
    Main --> Pool
    Main --> Gin
```

### Startup flow

```mermaid
sequenceDiagram
    participant Main as cmd/api
    participant Cfg as internal/config
    participant DB as PostgreSQL (pgx pool)
    participant Srv as internal/server
    Main->>Cfg: LoadConfig() — .env, defaults, required-var checks
    Main->>DB: Connect, ping with timeout
    Main->>Srv: New(cfg, pool, queries) — build router and routes
    Srv-->>Main: Serving on PORT (default 6060)
    Note over Srv: SIGINT/SIGTERM triggers graceful shutdown (10s grace)
```

## Tech stack

| Layer | Choice |
| --- | --- |
| Backend | Go (module targets Go 1.26), Gin |
| Database | PostgreSQL via pgx/v5 connection pool |
| Queries / migrations | sqlc (typed generated queries), goose (SQL migrations) |
| Auth | bcrypt (`golang.org/x/crypto`), JWT (`golang-jwt/jwt/v5`) |
| Config | `joho/godotenv` + hand-rolled validation |
| Frontend | Next.js 16 / React 19 starter (not yet developed) |
| Tooling | Makefile, air (live reload), golangci-lint, GitHub Actions |

## Project structure

```text
backend/
  cmd/api/            entrypoint: config, DB connection, server start
  internal/auth/      handlers, service, middleware, password hashing, tests
  internal/config/    environment loading and validation (+ tests)
  internal/db/        pgx pool, goose migrations, sqlc queries + generated code
  internal/jwt/       access/refresh token manager
  internal/logger/    slog bootstrap
  internal/server/    Gin router, health/ping, route wiring, shutdown
  Makefile            dev/build/run/test/lint/migrate targets
frontend/             Next.js starter app (placeholder)
docs/                 architecture.md, api.md
```

More detail: [backend/README.md](backend/README.md),
[docs/architecture.md](docs/architecture.md), [docs/api.md](docs/api.md).

## Getting started

Prerequisites: Go, PostgreSQL, and `goose` for migrations (see
[backend/README.md](backend/README.md) for the full list).

```bash
cd backend
cp .env.example .env   # fill in DATABASE_URL and JWT secrets
go mod download
make migrate-up        # goose -dir internal/db/migrations postgres "$DATABASE_URL" up
make run               # go run ./cmd/api
```

The API listens on `PORT` (default `6060`) and refuses to start when a required
variable is missing.

Useful Makefile targets: `make dev` (air live reload), `make build`,
`make test`, `make test-cover`, `make lint`, `make vet`, `make migrate-down`.

The frontend starter runs independently:

```bash
cd frontend
npm install
npm run dev
```

### Environment variables

From `backend/.env.example` (names only):

| Variable | Required | Purpose |
| --- | --- | --- |
| `DATABASE_URL` | yes | PostgreSQL connection string |
| `JWT_ACCESS_SECRET` | yes | Signs access tokens |
| `JWT_REFRESH_SECRET` | yes | Signs refresh tokens |
| `PORT` | no | Listen port (default `6060`) |
| `APP_ENV` | no | Environment name (default `development`) |
| `CORS_ALLOWED_ORIGINS` | no | Comma-separated origin allowlist; empty allows all |

## API

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `GET` | `/health` | none | Liveness/readiness with DB ping; `503` when the DB is unreachable |
| `GET` | `/api/v1/ping` | none | Round-trip check, returns `{"message":"pong"}` |
| `POST` | `/api/v1/auth/register` | none | Create account (`fullname`, `email`, `password`) |
| `POST` | `/api/v1/auth/login` | none | Log in, returns access + refresh tokens and user |
| `POST` | `/api/v1/auth/refresh` | refresh token | Exchange a refresh token (`refresh_token`) |
| `GET` | `/api/v1/auth/me` | Bearer access token | Current user |

## Testing

```bash
cd backend
make test          # go test ./...
make test-cover    # coverage profile + per-function summary
```

Current coverage: config loading/validation and an end-to-end auth flow
(register → login → refresh → me, plus validation failures) exercised through
`httptest`. CI additionally runs the suite with `-race`.

## Design tradeoffs

- **Schema-first durability:** runs and step logs are modelled in Postgres from
  day one, so execution state has a durable home before the engine exists — at
  the cost of designing tables ahead of the runtime that will stress them.
- **sqlc over an ORM:** queries stay explicit SQL with generated type safety,
  at the cost of a code-generation step when queries change.
- **Layered backend** (`cmd` wiring, `internal/server` HTTP, `internal/db`
  persistence): packages test independently, at the cost of more boilerplate
  than a single-package service.
- **Monorepo with a placeholder frontend:** keeps the eventual dashboard next
  to the API, but the starter app currently adds noise.

## Limitations / roadmap

- No workflow CRUD, scheduler, or step executor yet — the core engine is the
  next milestone; `workflows`, `workflow_runs`, `step_execution_logs`, and
  `api_keys` tables exist but have no handlers.
- The frontend is the unmodified create-next-app template and does not call
  the API.
- `docs/api.md` and `docs/architecture.md` describe some middleware and
  response shapes that the current `internal/server` code does not implement;
  treat the code (and the table above) as the source of truth.
- Compiled binaries (`backend/api.exe`, `backend/bin/api.exe`) are committed to
  the repo.
