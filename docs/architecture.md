# Backend architecture

The backend is a single Go service that exposes a JSON HTTP API and talks to
PostgreSQL through `pgx`. The code is deliberately layered so the HTTP surface,
configuration and persistence can be tested independently.

## Layers

```
cmd/api            → wiring only: build config, connect, start the server
internal/server    → Gin router, middleware chain, handlers
internal/config    → environment loading and validation
internal/db        → pgx pool, migrations, generated queries (sqlc)
internal/logger    → slog bootstrap used by every package
```

Dependencies only point inwards: `cmd/api` may import any internal package, but
`internal/server` never imports `cmd/api`, and `internal/db` knows nothing about
HTTP.

## Startup sequence

1. `logger.Init()` installs the process wide `slog` handler (JSON when
   `APP_ENV=production` or `GIN_MODE=release`, text otherwise).
2. `config.LoadConfig()` loads `.env` when present, applies defaults and exits
   with a structured error when a required variable is missing.
3. `db.ConnectDatabase(ctx, url)` parses the DSN, applies pool tuning, pings once
   with a 10 second budget and returns the pool.
4. `server.New(cfg, pool)` builds the router, registers middleware and routes,
   and records the start time used by the health probe.
5. `StartServer()` serves until `SIGINT`/`SIGTERM`, then shuts down with a 10
   second grace period.

## Middleware chain

Requests flow through (in order):

| Middleware | Responsibility |
| --- | --- |
| `gin.Recovery()` | Converts panics into `500` responses |
| `SlogLogger()` | Structured access log: status, method, path, IP, latency |
| `RequestID()` | Reads or generates `X-Request-ID` and stores it in the context |
| `SecurityHeaders()` | Hardens responses against sniffing and framing |
| `CORSMiddleware()` | Applies the configured origin allowlist |
| `BodyLimit()` | Caps request bodies at 1 MiB |

## Handlers

Handlers are thin: they validate the request, call into a service or the pool and
write a typed response. `healthHandler` is the only handler that touches the
database directly; it pings the pool with a two second budget so a stalled
database cannot hang the probe.

## Errors

Errors are returned as `{"error": "<code>", ...}` with a stable code string.
Unknown routes and unsupported methods are handled by `notFoundHandler` and
`methodNotAllowedHandler` so API clients never receive gin's plain text default.

## Database

Migrations live in `internal/db/migrations` and are applied with `goose`. Queries
are written in `internal/db/queries` and compiled to typed Go code with `sqlc`
using the settings in `sqlc.yaml`.

## Testing strategy

- Pure helpers (`config`, `server` middleware) are covered by table driven unit
  tests.
- Handlers are exercised through `httptest` with a `nil` pool, so the suite runs
  without a database.
- `make test` and CI run `go test -race ./...`.

## Next steps

- Authentication middleware backed by the `users` and `api_keys` tables.
- Workflow CRUD handlers generated from `sqlc` queries.
- Structured run execution with step level logging.
