# onrun API reference

Base URL: `http://localhost:6060`

All responses are JSON. Errors use a flat object with an `error` code field so
clients can branch on the code instead of the message.

Common response headers:

| Header | Notes |
| --- | --- |
| `X-Request-ID` | 32 character identifier, echoed from the request when supplied |
| `X-Content-Type-Options` | `nosniff` |
| `Access-Control-Allow-Origin` | `*` or the matched allowlisted origin |

## GET /health

Liveness and readiness probe. When the pool is reachable the endpoint answers
`200`, otherwise it answers `503` with `status: "degraded"`.

```json
{
  "status": "ok",
  "service": "onrun-backend",
  "version": "dev",
  "db": "up",
  "uptime_seconds": 42,
  "timestamp": "2026-12-04T09:15:22Z"
}
```

| Field | Type | Description |
| --- | --- | --- |
| `status` | string | `ok` or `degraded` |
| `service` | string | Constant service name |
| `version` | string | Build version, overridable with `-ldflags` |
| `db` | string | `up` or `down` |
| `uptime_seconds` | number | Seconds since the process started serving |
| `timestamp` | string | RFC3339 UTC timestamp |

## GET /api/v1/ping

Round-trip check that also echoes the request identifier.

```json
{
  "message": "pong",
  "request_id": "6d1f0e1c6f3d4c9484c6d1f0e1c6f3d4"
}
```

## Error responses

| Status | `error` | When |
| --- | --- | --- |
| `404` | `not_found` | Unknown path |
| `405` | `method_not_allowed` | Known path, unsupported verb |
| `413` | `payload_too_large` | Body above `1 MiB` |

```json
{ "error": "not_found", "path": "/missing" }
```

```json
{ "error": "method_not_allowed", "method": "POST", "path": "/health" }
```

```json
{ "error": "payload_too_large", "max_bytes": 1048576 }
```
