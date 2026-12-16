# VendorSaathi Backend

Phase 1 Go backend foundation for VendorSaathi.

## Layout

- `cmd/api` - HTTP API server
- `cmd/migrate` - forward-only SQL migrations (`up`, `status`)
- `cmd/bootstrap-admin` - idempotent super admin bootstrap
- `internal/config` - env config loading/validation
- `internal/migrations` - embedded SQL migrations and runner
- `internal/platform/postgres` - Postgres connection helper
- `internal/identity` - identity domain, repository, service
- `internal/httpx` - router, middleware, handlers, response/errors
- `internal/audit` - audit logging helper

## Commands

Run from `backend/`:

```bash
go mod tidy
gofmt -w .
go vet ./...
go test ./...
go run ./cmd/migrate up
go run ./cmd/migrate status
go run ./cmd/bootstrap-admin
go run ./cmd/api
```

## Environment Variables

Names only; provide values through your local environment or deployment secret manager. Do not commit secrets.

- `APP_ENV` - `development|test|production` (default `development`)
- `APP_PORT` / `HTTP_PORT` / `PORT` - HTTP port (default `8080`)
- `DATABASE_URL` - Postgres connection string (required)
- `JWT_SIGNING_SECRET` - JWT signing secret (required)
- `CORS_ALLOWED_ORIGINS` / `APP_ALLOWED_ORIGINS` - comma-separated allowed origins
- `LOG_LEVEL` - log level (default `info`)
- `SESSION_TTL` - access token/session TTL (default `15m`)
- `REFRESH_TTL` - refresh token TTL (default `168h`)
- `SUPER_ADMIN_EMAIL` - bootstrap-admin email
- `SUPER_ADMIN_PASSWORD` - bootstrap-admin password
- `SUPER_ADMIN_NAME` - bootstrap-admin display name (optional)

## API Notes

- API routes are under `/api/v1`.
- `/health` and `/ready` are outside `/api/v1`.
- Responses use the envelope `{ "data": ..., "meta": { "request_id", "served_at" } }`.
- Errors use `{ "error": { "code", "message", "field_errors", "retryable" }, "meta": ... }`.
- Auth uses Bearer access tokens and HttpOnly refresh cookies.
- Raw refresh tokens are never stored; refresh token hashes are stored in `user_sessions`.

## Limitations

- No email provider is configured. Email verification and password reset tokens are generated, hashed, and persisted for flow correctness, but raw tokens are not exposed by API responses.
- Auth endpoint rate limiting is basic in-memory per process/IP and is not distributed across instances.
- Integration tests that require a database skip when `DATABASE_URL` is not set. When set, they expect a fresh/empty database and refuse to run against a non-empty database.
