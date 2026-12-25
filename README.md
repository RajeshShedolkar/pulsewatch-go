# PulseWatch — Go Uptime Monitoring Platform

A locally runnable, deliberately incomplete production-style backend project.
Build it incrementally by solving the issues in `docs/ISSUES.md`.

## Product
Users register HTTP/HTTPS endpoints as monitors. A scheduler dispatches checks,
workers probe endpoints concurrently, results are persisted, and monitor state
is exposed through an API.

## Stack
- Go 1.23+
- `net/http` (no framework)
- PostgreSQL 16
- Redis 7 (reserved for later cache / distributed coordination exercises)
- Docker Compose

## Run locally
1. Install Go 1.23+ and Docker Desktop.
2. Copy `.env.example` to `.env` (optional; defaults are provided).
3. Start dependencies:
   ```bash
   docker compose up -d
   ```
4. Run the API:
   ```bash
   go mod download
   go run ./cmd/api
   ```
5. Health check:
   ```bash
   curl http://localhost:8080/health
   ```

The initial API is intentionally small. The database schema is in
`migrations/000001_init.up.sql`. Apply it manually for now:
```bash
docker compose exec -T postgres psql -U pulsewatch -d pulsewatch < migrations/000001_init.up.sql
```

## Starter endpoints
- `GET /health`
- `GET /api/v1/monitors`
- `POST /api/v1/monitors`
- `GET /api/v1/monitors/{id}`
- `DELETE /api/v1/monitors/{id}`

Some endpoints are intentionally incomplete or have known design limitations.
Treat `docs/ISSUES.md` as the assignment backlog, not as documentation of fixes.

## Suggested workflow
- Work on one issue at a time.
- Before coding: explain the current flow and identify the relevant packages.
- Add tests for the behaviour you change.
- Run `go test ./...` after each issue.
- Keep a short `docs/learning-log.md` with concepts you discover.

## Project rules
- Do not add a web framework unless an issue explicitly asks you to compare one.
- Prefer small interfaces at package boundaries.
- Keep handlers thin; business rules belong in services.
- Never log secrets or full authorization headers.
- Validate and bound all user-controlled input.
