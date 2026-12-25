# PulseWatch issue backlog

Solve in order. Each issue should end with tests and a short explanation of the trade-offs.
Do not implement the whole backlog at once.

## Level 1 — Go and API foundations
1. **[Easy] Correct not-found handling** — `GET /monitors/{id}` currently turns every repository error into 500. Return 404 for missing records; introduce a repository-level not-found sentinel.
2. **[Easy] Strict request decoding** — reject unknown JSON fields and trailing JSON values; cap request body size.
3. **[Easy] Delete semantics** — deleting a missing monitor should return 404, not 204.
4. **[Easy] Add pagination** — support `limit` and `offset` on list; set safe defaults and maximums.
5. **[Easy] Add unit tests** — test validation boundaries, malformed IDs, and handler status codes.

## Level 2 — Codebase design
6. **[Medium] Add structured errors** — distinguish validation, not-found, conflict, and internal failures without leaking DB details.
7. **[Medium] Add request ID middleware** — accept or generate an ID and include it in response headers and logs.
8. **[Medium] Add structured logging** — use `log/slog`; include method, path, status, duration, and request ID.
9. **[Medium] Add configuration validation** — fail fast for invalid addresses, DSNs, and unreasonable pool settings.
10. **[Medium] Add database migrations runner** — make schema setup repeatable and versioned.

## Level 3 — Concurrency and background processing
11. **[Hard] Implement HTTP checker** — perform bounded GET requests, record status code and latency, and always close response bodies.
12. **[Hard] Implement worker pool** — fixed number of workers consume check jobs; support cancellation and clean shutdown.
13. **[Hard] Implement scheduler** — dispatch enabled monitors according to their interval without spawning an unbounded goroutine per monitor.
14. **[Hard] Add timeout and retry policy** — per-check timeout, bounded retries, exponential backoff, and jitter.
15. **[Hard] Persist check results** — save result history and update current monitor status safely.

## Level 4 — Production readiness
16. **[Hard] Prevent SSRF** — block loopback, private, link-local, and metadata IP ranges; re-check resolved addresses to reduce DNS rebinding risk.
17. **[Hard] Add rate limiting** — per-client token bucket with bounded memory and clear 429 responses.
18. **[Hard] Add graceful worker shutdown** — stop scheduling, drain or cancel queued jobs, and wait for workers within a deadline.
19. **[Hard] Add observability** — expose Prometheus-compatible metrics for checks, failures, latency, queue depth, and worker utilization.
20. **[Hard] Add Redis caching** — cache monitor reads with TTL and invalidate on writes; document cache consistency.
21. **[Hard] Add integration tests** — use testcontainers or a disposable Compose DB; test migrations and repository behaviour.
22. **[Hard] Add load test** — use k6 to test monitor CRUD and check throughput; report p50/p95/p99 and error rate.
23. **[Hard] Add authentication** — API keys hashed at rest, constant-time verification, key rotation, and owner scoping.
24. **[Hard] Add deployment hardening** — Dockerfile, non-root user, health/readiness checks, resource limits, and environment-based secrets.

## Definition of done
- Tests cover success, failure, and boundary conditions.
- `go test ./...` passes.
- `go test -race ./...` passes for concurrency changes.
- No goroutine, DB row, response body, or ticker is left unmanaged.
- Explain complexity, failure modes, and operational trade-offs.
