# PulseWatch — Detailed Engineering Issue Backlog

A practical, production-oriented Go backend project for learning through implementation.

## How to work through this backlog

Solve issues in order. Do not implement the whole backlog at once.

For every issue:

1. Understand the problem and the real-world scenario.
2. Explore the existing codebase and identify the relevant files.
3. Decide on an implementation approach before coding.
4. Implement the change.
5. Add tests for success, failure, and boundary cases.
6. Run the relevant tests and `go test ./...`.
7. Review the trade-offs and explain why the implementation works.
8. Commit the completed change to Git.

---

# Level 1 — Go and API Foundations

**Goal:** Build confidence with Go fundamentals, HTTP behaviour, validation, database interaction, and error handling.

## Issue #1 — Correct Not-Found Handling

**Difficulty:** Easy

### Problem
`GET /api/v1/monitors/{id}` currently returns `500 Internal Server Error` for every repository error. A missing record is not an internal server failure; it should return `404 Not Found`.

### Real-world scenario
A client requests a monitor that does not exist:

```http
GET /api/v1/monitors/99999
```

The database has no monitor with ID `99999`.

### Current behaviour

```http
HTTP/1.1 500 Internal Server Error
Content-Type: application/json
```

```json
{
  "error": "internal_error"
}
```

### Expected behaviour

```http
HTTP/1.1 404 Not Found
Content-Type: application/json
```

```json
{
  "error": "monitor_not_found"
}
```

### What needs to change
1. Detect `pgx.ErrNoRows` in the PostgreSQL repository.
2. Translate the database-specific error into an application-level sentinel error such as `monitor.ErrNotFound`.
3. Propagate the application-level error through the service.
4. In the HTTP handler, use `errors.Is()` to identify `monitor.ErrNotFound`.
5. Return `404` for missing records, `500` for unexpected database failures, and `400` for malformed IDs.

### Acceptance criteria

| Scenario | Expected HTTP status |
|---|---:|
| Existing monitor | 200 |
| Missing monitor | 404 |
| Invalid ID such as `abc` | 400 |
| Database unavailable | 500 |

### Concepts to learn
- Sentinel errors
- `errors.Is`
- Error propagation
- Repository/service/handler separation
- HTTP status semantics

---

## Issue #2 — Strict Request Decoding

**Difficulty:** Easy

### Problem
The current JSON decoder can silently ignore unknown JSON fields and may accept a valid JSON object followed by additional JSON data. Request bodies are also not explicitly size-limited.

### Real-world scenario
The API expects:

```go
Interval int `json:"interval_seconds"`
```

But a client sends:

```json
{
  "name": "Google",
  "url": "https://google.com",
  "interval": 60
}
```

The field `interval` is unknown. The decoder may ignore it, leaving `Interval` at its zero value. The client should receive a clear validation response instead of having the typo silently ignored.

Another invalid request:

```json
{"name":"Google"} {"name":"Yahoo"}
```

Two JSON values should not be accepted as one request.

### Expected behaviour
Unknown fields, malformed JSON, trailing JSON values, and oversized request bodies should be rejected.

Example response:

```json
{
  "error": "invalid_json",
  "message": "unknown field: interval"
}
```

Use HTTP `400 Bad Request` for invalid JSON and `413 Request Entity Too Large` for a body that exceeds the configured limit.

### What needs to change
1. Use `json.Decoder.DisallowUnknownFields()`.
2. Use `http.MaxBytesReader()` to cap the request body.
3. After decoding the first object, attempt another decode and require `io.EOF`.
4. Return a clear error response for malformed or unsupported input.
5. Keep the request-size limit configurable or define a sensible constant.

### Acceptance criteria

| Input | Expected result |
|---|---|
| Valid JSON with known fields | Accepted |
| Unknown field | 400 |
| Malformed JSON | 400 |
| Two JSON objects in one body | 400 |
| Body larger than configured limit | 413 |

### Concepts to learn
- `encoding/json`
- `json.Decoder`
- `DisallowUnknownFields`
- `io.EOF`
- `http.MaxBytesReader`
- Request validation and resource limits

---

## Issue #3 — Correct Delete Semantics

**Difficulty:** Easy

### Problem
Deleting a monitor that does not exist currently returns `204 No Content`. This makes the client believe that a record was deleted even though no record matched the requested ID.

### Real-world scenario

```http
DELETE /api/v1/monitors/99999
```

There is no monitor with ID `99999`.

### Expected behaviour
For an existing monitor:

```http
HTTP/1.1 204 No Content
```

For a missing monitor:

```http
HTTP/1.1 404 Not Found
Content-Type: application/json
```

```json
{
  "error": "monitor_not_found"
}
```

### What needs to change
1. Inspect the result of the PostgreSQL delete operation.
2. Check the number of affected rows using `RowsAffected()`.
3. If zero rows were affected, return the application-level `ErrNotFound`.
4. Propagate the error through the service.
5. Map the error to HTTP `404` in the handler.

### Acceptance criteria

| Scenario | Expected HTTP status |
|---|---:|
| Existing monitor deleted | 204 |
| Missing monitor | 404 |
| Invalid ID | 400 |
| Database error | 500 |

### Concepts to learn
- `RowsAffected`
- Database command results
- Error propagation
- HTTP DELETE semantics

---

## Issue #4 — Add Pagination

**Difficulty:** Easy

### Problem
`GET /api/v1/monitors` currently returns all monitors in one response. If the platform has a very large number of monitors, fetching every record at once can increase database load, memory consumption, response size, and latency.

### Real-world scenario
A platform has one million monitors. A client only needs the next 20 records, not the entire table.

### Expected API

```http
GET /api/v1/monitors?limit=20&offset=40
```

This requests 20 records after skipping the first 40.

### Example response

```json
{
  "data": [
    {
      "id": 41,
      "name": "Google",
      "url": "https://google.com"
    }
  ],
  "pagination": {
    "limit": 20,
    "offset": 40
  }
}
```

### What needs to change
1. Parse `limit` and `offset` query parameters.
2. Define a safe default limit.
3. Define and enforce a maximum limit.
4. Reject or safely handle negative and malformed values.
5. Pass pagination values through the service to the repository.
6. Add `LIMIT` and `OFFSET` to the SQL query.
7. Return pagination metadata in the API response.

### Acceptance criteria

| Request | Expected result |
|---|---|
| No parameters | Default limit and offset |
| `limit=20` | At most 20 records |
| Limit above maximum | Maximum limit enforced or clear validation response |
| `offset=40` | First 40 records skipped |
| Negative or malformed offset | 400 or a clearly documented default policy |

### Concepts to learn
- URL query parameters
- SQL `LIMIT` and `OFFSET`
- API response design
- Resource management
- Input validation

---

## Issue #5 — Add Unit Tests

**Difficulty:** Easy

### Problem
Manual testing does not reliably detect regressions. A code change can break previously working behaviour without being noticed.

### Real-world scenario
A developer changes monitor URL validation. A URL that was previously accepted is now rejected. Automated tests should detect the regression.

### Expected behaviour

```bash
go test ./...
```

should execute the project's automated tests.

### What needs to change
Add tests for:
- `Service.Create()`
- `Service.Get()`
- `Service.Delete()`
- HTTP handlers
- Valid and invalid inputs
- Error cases

Use fake repositories for service unit tests and `httptest` for HTTP handler tests where appropriate.

### Acceptance criteria
- Valid input
- Empty monitor name
- Invalid URL
- Minimum interval
- Maximum interval
- Invalid monitor ID
- Missing monitor
- Repository/database failure
- Expected HTTP status codes

### Concepts to learn
- Go `testing` package
- Table-driven tests
- `httptest`
- Interfaces and test doubles
- Unit test boundaries
- Test coverage

---

# Level 2 — Codebase Design

**Goal:** Improve maintainability, error consistency, configuration, and observability.

## Issue #6 — Add Structured Errors

**Difficulty:** Medium

### Problem
The application needs a consistent way to distinguish validation errors, missing records, conflicts, and unexpected internal failures. Returning the same generic error for every failure makes the API difficult to use and debug.

### Real-world scenario
Different failures happen:
- A client sends invalid input.
- A requested monitor does not exist.
- A monitor conflicts with an existing record.
- The database is unavailable.

These cases should not all produce the same response.

### Expected API responses

Validation error:

```json
{
  "error": "validation_error",
  "message": "monitor name is required"
}
```

Not found:

```json
{
  "error": "not_found",
  "message": "monitor does not exist"
}
```

Conflict:

```json
{
  "error": "conflict",
  "message": "monitor already exists"
}
```

Internal failure:

```json
{
  "error": "internal_error",
  "message": "an unexpected error occurred"
}
```

### What needs to change
1. Define application-level error types or sentinels.
2. Wrap errors where useful so the original cause is retained.
3. Classify validation, not-found, conflict, and internal errors.
4. Map classified errors to consistent HTTP responses.
5. Log internal details on the server without exposing database details to clients.

### Acceptance criteria
- Each known application error maps to the correct HTTP status.
- Unknown errors return a generic `500`.
- Internal database details are not exposed in API responses.
- Tests cover each error category.

### Concepts to learn
- Custom errors
- Error wrapping
- `errors.Is`
- `errors.As`
- API error design
- Separation of concerns

---

## Issue #7 — Add Request ID Middleware

**Difficulty:** Medium

### Problem
When many requests execute at the same time, it can be difficult to identify which log entries belong to the same request.

### Real-world scenario
A request passes through the HTTP handler, service, and repository. An error occurs in the repository. Developers need a way to connect all log entries related to that request.

### Expected behaviour

Example response header:

```http
X-Request-ID: req-abc123
```

The same ID should be available in application logs and request context.

### What needs to change
1. Create request ID middleware.
2. Read an incoming request ID if one is provided.
3. Validate the incoming value before trusting it.
4. Generate a new unique ID when one is absent or invalid.
5. Add the ID to the response header.
6. Store the ID in the request context.
7. Make it available to downstream handlers and logs.

### Acceptance criteria
- A request without an ID receives a generated ID.
- A valid incoming ID is handled according to the documented policy.
- The response contains `X-Request-ID`.
- The ID is accessible from the request context.
- Tests cover generated and supplied IDs.

### Concepts to learn
- HTTP middleware
- `context.Context`
- UUIDs or another unique ID strategy
- Request tracing
- Context propagation

---

## Issue #8 — Add Structured Logging

**Difficulty:** Medium

### Problem
Plain-text logs are difficult to filter, search, and process consistently in production.

### Current style

```text
method=GET path=/health status=200 duration=1ms
```

### Expected style

Use Go's `log/slog` package to produce structured logs.

```json
{
  "time": "2026-12-31T10:00:00Z",
  "level": "INFO",
  "msg": "http_request",
  "method": "GET",
  "path": "/health",
  "status": 200,
  "duration_ms": 1.2,
  "request_id": "req-abc123"
}
```

### What needs to change
1. Configure a JSON `slog` logger.
2. Replace relevant plain-text logging with structured logging.
3. Log HTTP method, path, status, duration, and request ID.
4. Use appropriate log levels for normal requests and failures.
5. Avoid logging secrets, authorization headers, or sensitive request data.

### Acceptance criteria
- HTTP request logs are structured JSON.
- Required fields are present.
- Error logs use suitable levels.
- Sensitive values are not logged.
- Tests or a manual verification demonstrate the output format.

### Concepts to learn
- `log/slog`
- Structured logging
- Log levels
- Observability
- Safe logging practices

---

## Issue #9 — Add Configuration Validation

**Difficulty:** Medium

### Problem
Invalid configuration can cause the application to start in a broken state and fail later when requests arrive.

### Real-world scenario

```env
HTTP_ADDR=invalid-address
DATABASE_URL=wrong-database-url
```

The application should detect invalid configuration during startup and fail with a useful message.

### Expected behaviour

```text
configuration error:
invalid HTTP address
```

### What needs to change
1. Validate the HTTP listen address.
2. Validate the database DSN.
3. Validate connection pool settings.
4. Check required environment variables.
5. Define sensible defaults for optional settings.
6. Fail fast with clear startup errors.

### Acceptance criteria
- Valid configuration starts successfully.
- Invalid HTTP address fails startup.
- Invalid database configuration fails startup.
- Unreasonable pool settings are rejected.
- Error messages identify the invalid setting without exposing secrets.

### Concepts to learn
- Configuration management
- Environment variables
- Fail-fast principle
- Input validation
- Startup lifecycle

---

## Issue #10 — Add Database Migrations Runner

**Difficulty:** Medium

### Problem
The database schema currently requires manual SQL execution. As the schema changes, manually applying SQL becomes error-prone and difficult to reproduce across developer machines and environments.

### Real-world scenario

```sql
ALTER TABLE monitors
ADD COLUMN description TEXT;
```

The same schema change must be applied consistently in development, testing, and production.

### Expected behaviour

```bash
go run ./cmd/migrate up
```

and:

```bash
go run ./cmd/migrate down
```

The exact command structure may be chosen during implementation.

### What needs to change
1. Integrate a migration tool.
2. Track applied migration versions.
3. Support up and down migrations.
4. Make migration execution repeatable.
5. Document how migrations are created and run.
6. Decide how the application should behave when migrations are pending or fail.

### Acceptance criteria
- A fresh database can be initialized using migrations.
- Applied migrations are tracked.
- Already-applied migrations are not incorrectly re-applied.
- Rollback behaviour is documented and tested.
- Migration failures are reported clearly.

### Concepts to learn
- Database versioning
- Schema evolution
- Migration management
- Rollbacks
- Deployment sequencing

---

# Level 3 — Concurrency and Background Processing

**Goal:** Learn goroutines, channels, worker pools, scheduling, retries, and reliable background processing.

## Issue #11 — Implement HTTP Checker

**Difficulty:** Hard

### Problem
Users can register monitors, but the platform does not yet perform the actual HTTP checks.

### Real-world scenario

```json
{
  "name": "Google",
  "url": "https://google.com",
  "interval_seconds": 60
}
```

The platform needs to send an HTTP GET request to the target and determine whether it is reachable.

### Expected result for a successful check

```json
{
  "monitor_id": 1,
  "is_up": true,
  "status_code": 200,
  "latency_ms": 120
}
```

### Expected result for a failed check

```json
{
  "monitor_id": 1,
  "is_up": false,
  "status_code": 0,
  "latency_ms": 5000,
  "error_message": "connection timeout"
}
```

### What needs to change
1. Create an HTTP client with an explicit timeout.
2. Send a GET request to the monitor URL.
3. Capture the HTTP status code.
4. Measure request latency.
5. Handle connection and timeout errors.
6. Always close the response body.
7. Define and document what counts as an "up" monitor.

### Acceptance criteria
- A reachable test endpoint produces a successful result.
- A non-success response is handled according to the documented health policy.
- An unreachable endpoint produces a failure result.
- A slow endpoint respects the configured timeout.
- Response bodies are always closed.

### Concepts to learn
- `net/http`
- HTTP clients
- Timeouts
- Latency measurement
- Resource management
- Error handling

---

## Issue #12 — Implement Worker Pool

**Difficulty:** Hard

### Problem
Creating one goroutine for every monitor check can lead to unbounded concurrency and excessive resource consumption.

### Real-world scenario
There are 10,000 pending monitor checks, but the application should execute no more than 20 checks concurrently.

### Expected architecture

```text
10,000 Check Jobs
        |
        v
    Jobs Channel
        |
        v
  +-----+-----+-----+-----+
  |     |     |     |     |
Worker Worker Worker Worker
  1     2     3     4
```

The diagram illustrates four workers. The actual worker count should be configurable; the example target is 20.

### What needs to change
1. Define a check job type.
2. Create a jobs channel.
3. Start a fixed number of workers.
4. Make workers consume and process jobs.
5. Handle job failures without stopping unrelated workers.
6. Support context cancellation.
7. Manage worker lifecycle and completion.

### Acceptance criteria
- 100 submitted jobs can be processed.
- Maximum concurrent jobs never exceed the configured worker count.
- A failed job does not stop unrelated jobs.
- Cancellation stops workers according to the defined shutdown policy.
- Tests do not leak goroutines.

### Concepts to learn
- Goroutines
- Channels
- `sync.WaitGroup`
- Context cancellation
- Concurrency limits
- Worker lifecycle

---

## Issue #13 — Implement Scheduler

**Difficulty:** Hard

### Problem
Monitors need to be checked automatically according to their configured `interval_seconds`.

### Real-world scenario

| Monitor | Interval |
|---|---:|
| Google | 60 seconds |
| GitHub | 30 seconds |
| Internal API | 120 seconds |

The scheduler should dispatch checks at the appropriate intervals.

### Expected behaviour
- Enabled monitors are scheduled.
- Disabled monitors are not scheduled.
- Each monitor follows its configured interval.
- Jobs are dispatched to the worker pool.
- The scheduler does not create an unbounded number of goroutines.
- Slow workers or a full queue are handled using a documented backpressure policy.

### What needs to change
1. Define the scheduler's responsibilities.
2. Load enabled monitors.
3. Track when each monitor is due.
4. Dispatch due checks to the worker pool.
5. Handle monitors being enabled, disabled, added, or updated.
6. Support scheduler cancellation and shutdown.

### Acceptance criteria
- A monitor is dispatched according to its interval.
- Disabled monitors are skipped.
- A slow check does not cause unlimited goroutine creation.
- Scheduler cancellation works.
- Queue saturation follows a defined policy.

### Concepts to learn
- `time.Ticker`
- Scheduling
- Channels
- Backpressure
- Concurrency control
- Background services

---

## Issue #14 — Add Timeout and Retry Policy

**Difficulty:** Hard

### Problem
A target endpoint may be temporarily unavailable or slow. Without timeouts and a retry policy, workers can remain occupied too long or transient failures can be treated as permanent.

### Real-world scenario
A check fails due to a temporary network error. The platform may retry, but it should not retry forever or overwhelm the target.

### Expected behaviour

```text
Attempt 1 -> Failed
Wait 1 second

Attempt 2 -> Failed
Wait 2 seconds

Attempt 3 -> Success
```

This is an illustrative sequence. The actual policy should be configurable and documented.

### What needs to change
1. Apply a timeout to each check attempt.
2. Set a maximum retry count.
3. Implement exponential backoff.
4. Add jitter to avoid synchronized retries.
5. Respect context cancellation.
6. Retry only errors considered transient.
7. Avoid retrying indefinitely.

### Acceptance criteria
- A successful first attempt is not retried.
- A transient failure is retried within the configured limit.
- A permanent failure is not retried unnecessarily.
- Backoff increases between attempts.
- Cancellation stops future attempts.
- Total execution time is bounded.

### Concepts to learn
- Exponential backoff
- Jitter
- Retry classification
- Context cancellation
- Resilience
- Failure handling

---

## Issue #15 — Persist Check Results

**Difficulty:** Hard

### Problem
The platform needs to retain the results of checks so users can inspect historical availability and latency.

### Real-world scenario
A user wants to know:
- How often was a website down yesterday?
- How many checks failed in the last 24 hours?
- What was the average response time?
- What was the most recent check result?

### Expected database records

| monitor_id | is_up | status_code | latency_ms |
|---|---|---:|---:|
| 1 | true | 200 | 120 |
| 1 | false | 0 | 5000 |
| 1 | true | 200 | 95 |

### What needs to change
1. Persist every completed check result.
2. Update the monitor's current status.
3. Define safe transaction boundaries for related database updates.
4. Handle failures while persisting results.
5. Add queries for historical results.
6. Add appropriate indexes where required.

### Acceptance criteria
- Successful checks are persisted.
- Failed checks are persisted.
- Current monitor status is updated consistently.
- Historical results can be queried.
- Database failures are handled and logged.
- Tests cover the persistence and update behaviour.

### Concepts to learn
- SQL transactions
- Data consistency
- Database indexing
- Historical data
- Repository design

---

# Level 4 — Production Readiness

**Goal:** Build security, scalability, observability, testing, and deployment skills.

## Issue #16 — Prevent SSRF

**Difficulty:** Hard

### Problem
Users can submit URLs for monitoring. A malicious user could submit an internal address and cause the monitoring service to make requests to internal systems. This vulnerability is called Server-Side Request Forgery (SSRF).

### Real-world scenario

```text
http://127.0.0.1:8080/admin
```

A URL like this, or one that resolves to a private network or cloud metadata endpoint, must not be reachable through the monitoring service.

### What needs to change
1. Block loopback IP ranges.
2. Block private IP ranges.
3. Block link-local IP ranges.
4. Block cloud metadata destinations.
5. Validate resolved IP addresses before connecting.
6. Protect against DNS rebinding by ensuring the actual connection uses validated addresses.
7. Reconsider redirects so they cannot bypass destination validation.
8. Document the allowed destination policy.

### Acceptance criteria
- Loopback targets are blocked.
- Private network targets are blocked.
- Link-local targets are blocked.
- Metadata targets are blocked.
- Public targets can be checked.
- Redirects cannot bypass the security policy.
- DNS resolution and connection behaviour are tested.

### Concepts to learn
- Network security
- IP address validation
- DNS resolution
- SSRF
- Redirect handling
- Secure HTTP clients

---

## Issue #17 — Add Rate Limiting

**Difficulty:** Hard

### Problem
A client can send a large number of requests and consume API resources, making the service slow or unavailable for other clients.

### Real-world scenario
One client sends 10,000 requests in one second. Other users should still be able to use the API.

### Expected behaviour

For example, a client may be allowed 60 requests per minute. When the limit is exceeded:

```http
HTTP/1.1 429 Too Many Requests
Retry-After: 30
```

The exact rate and window should be configurable or clearly documented.

### What needs to change
1. Choose a client identity strategy.
2. Implement a token bucket or another documented rate-limiting algorithm.
3. Apply limits per client.
4. Make shared limiter state concurrency-safe.
5. Bound the memory used for client tracking.
6. Return `429 Too Many Requests` when the limit is exceeded.
7. Add useful rate-limit response headers where appropriate.

### Acceptance criteria
- Requests within the configured limit are allowed.
- Requests above the limit receive 429.
- Different clients are limited independently.
- Concurrent requests do not corrupt limiter state.
- Client tracking does not grow without bounds.

### Concepts to learn
- Token bucket
- Middleware
- Concurrency safety
- Rate limiting
- HTTP 429
- Memory management

---

## Issue #18 — Graceful Worker Shutdown

**Difficulty:** Hard

### Problem
When the application shuts down, workers may be processing jobs. Abrupt termination can leave jobs incomplete and resources unmanaged.

### Real-world scenario
Twenty workers are running checks when a deployment triggers an application restart. The application should stop accepting new work and handle in-flight jobs according to a clear shutdown policy.

### Expected behaviour
1. Stop scheduling new jobs.
2. Stop accepting new jobs into the worker system.
3. Drain queued jobs or cancel them according to the chosen policy.
4. Signal running workers.
5. Wait for workers up to a shutdown deadline.
6. Exit cleanly if the deadline expires.

### What needs to change
- Define a worker shutdown protocol.
- Coordinate scheduler and worker shutdown.
- Use context cancellation.
- Track worker completion.
- Ensure channels are closed safely and by the correct owner.
- Avoid goroutine leaks.

### Acceptance criteria
- New jobs stop being scheduled during shutdown.
- In-flight jobs follow the documented drain/cancel policy.
- Workers exit within the configured deadline.
- No goroutine is leaked.
- Shutdown is tested with active and queued jobs.

### Concepts to learn
- Context cancellation
- Channels
- `sync.WaitGroup`
- Graceful shutdown
- Resource lifecycle
- Goroutine leak prevention

---

## Issue #19 — Add Observability

**Difficulty:** Hard

### Problem
When the system becomes slow or unreliable, developers need data to identify the source of the problem.

### Real-world scenario
API requests are slow. Possible causes include:
- Database queries are slow.
- Workers are busy.
- The jobs queue is full.
- Target endpoints are failing.
- Check latency is increasing.

### Expected metrics

```text
pulsewatch_checks_total
pulsewatch_check_failures_total
pulsewatch_check_duration_seconds
pulsewatch_queue_depth
pulsewatch_active_workers
```

### What needs to change
1. Expose a Prometheus-compatible metrics endpoint.
2. Add counters for total checks and failures.
3. Add a histogram for check duration.
4. Track queue depth.
5. Track active worker count.
6. Avoid high-cardinality labels such as raw URLs or unbounded user IDs.

### Acceptance criteria
- Metrics endpoint exposes valid Prometheus metrics.
- Check totals and failures are counted.
- Check duration is recorded.
- Queue depth is observable.
- Active workers are observable.
- Metrics do not introduce unsafe high-cardinality labels.

### Concepts to learn
- Prometheus
- Counters
- Histograms
- Gauges
- Metrics cardinality
- Observability

---

## Issue #20 — Add Redis Caching

**Difficulty:** Hard

### Problem
Repeatedly fetching the same monitor data from PostgreSQL can increase database load. Redis can cache frequently requested monitor data.

### Real-world scenario
A monitor receives 1,000 GET requests in a short period. Instead of querying PostgreSQL for every request, the application can serve cache hits from Redis.

### Expected flow

```text
GET Monitor
     |
     v
 Redis Cache
     |
     +---- Cache Hit ----> Return Data
     |
     +---- Cache Miss
              |
              v
          PostgreSQL
              |
              v
          Update Cache
              |
              v
          Return Data
```

### What needs to change
1. Configure a Redis connection.
2. Design cache keys.
3. Define a TTL.
4. Read from cache before querying PostgreSQL.
5. Populate the cache on a miss.
6. Invalidate or update cache entries after writes and deletes.
7. Define behaviour when Redis is unavailable.
8. Document cache consistency trade-offs.

### Acceptance criteria
- A cache hit avoids a database read.
- A cache miss reads from PostgreSQL and populates Redis.
- Updates and deletes do not leave stale cache entries beyond the documented policy.
- Redis failure does not unexpectedly make the API unusable if database fallback is available.
- Tests cover hit, miss, invalidation, and Redis failure.

### Concepts to learn
- Redis
- Caching
- TTL
- Cache invalidation
- Cache consistency
- Fallback behaviour

---

## Issue #21 — Add Integration Tests

**Difficulty:** Hard

### Problem
Unit tests can validate individual functions, but they do not prove that the application works correctly with a real PostgreSQL database.

### Real-world scenario
A repository unit test passes using a fake implementation, but the actual SQL query fails against PostgreSQL. Integration tests should detect this.

### What needs to change
1. Use Testcontainers or a disposable Docker Compose PostgreSQL database.
2. Apply migrations in the test environment.
3. Test repository create, read, update, and delete behaviour as applicable.
4. Test missing-record behaviour.
5. Test transaction behaviour.
6. Clean up test resources and data.

### Acceptance criteria
- Tests use a real disposable PostgreSQL instance.
- Migrations run successfully.
- Repository operations are tested against PostgreSQL.
- Tests are isolated and repeatable.
- Test resources are cleaned up.

### Concepts to learn
- Integration testing
- Testcontainers
- Docker
- Database fixtures
- Test isolation
- Migration testing

---

## Issue #22 — Add Load Testing

**Difficulty:** Hard

### Problem
The application may work with a few requests but fail or become slow under higher concurrency. Performance needs to be measured.

### Real-world scenario
Before production launch, the team wants to understand how the API behaves under concurrent load.

### Example test configuration

```text
Virtual Users: 100
Duration: 5 minutes
Endpoint: POST /api/v1/monitors
```

This is an example workload, not a guaranteed capacity target.

### What needs to change
1. Use k6 to generate load.
2. Test monitor CRUD endpoints.
3. Measure request latency.
4. Report p50, p95, and p99 latency.
5. Measure throughput.
6. Calculate error rate.
7. Identify bottlenecks in the API, database, or worker system.
8. Record test conditions and results.

### Acceptance criteria
- A repeatable k6 script exists.
- Test workload is documented.
- p50, p95, and p99 are reported.
- Throughput is reported.
- Error rate is reported.
- Performance bottlenecks and limitations are documented.

### Concepts to learn
- Load testing
- k6
- Benchmarking
- Throughput
- Latency percentiles
- Bottleneck analysis

---

## Issue #23 — Add Authentication

**Difficulty:** Hard

### Problem
The API is currently public. Any client can create, read, or delete monitors. Users need to access only the resources they own.

### Real-world scenario
There are two users: User A and User B. User A creates a monitor. User B must not be able to read or delete User A's monitor.

### Expected behaviour

Requests include an API key:

```http
Authorization: Bearer <API_KEY>
```

Invalid or missing credentials should return:

```http
HTTP/1.1 401 Unauthorized
```

An authenticated user trying to access another user's resource should be denied according to the API's authorization policy, typically with:

```http
HTTP/1.1 403 Forbidden
```

### What needs to change
1. Generate API keys securely.
2. Store only secure hashes of API keys.
3. Implement authentication middleware.
4. Associate monitors with owners.
5. Enforce ownership in service/repository operations.
6. Support key rotation and revocation.
7. Verify keys using a constant-time comparison where applicable.
8. Avoid logging credentials.

### Acceptance criteria
- Missing credentials are rejected.
- Invalid credentials are rejected.
- Valid credentials authenticate the user.
- Users can access their own monitors.
- Users cannot access another user's monitors.
- Key rotation and revocation are tested.

### Concepts to learn
- Authentication
- Authorization
- API keys
- Cryptographic hashing
- Constant-time verification
- Middleware
- Resource ownership

---

## Issue #24 — Add Deployment Hardening

**Difficulty:** Hard

### Problem
An application that runs on a developer's machine is not automatically ready for production. Production deployment requires safer containers, health checks, resource limits, and secure configuration.

### Real-world scenario
The application needs to run in a containerized environment. It should not run as root or depend on developer-specific files and settings.

### What needs to change
1. Create a production Dockerfile.
2. Use a multi-stage build.
3. Run the application as a non-root user.
4. Add health and readiness checks.
5. Configure sensible resource limits.
6. Use environment-based secrets.
7. Ensure graceful shutdown works in the container.
8. Document the production startup process.

### Example verification

```bash
docker compose up -d
docker compose ps
```

The application and its dependencies should start and report healthy status according to the configured checks.

### Acceptance criteria
- A production image can be built.
- The container runs as a non-root user.
- Health and readiness checks work.
- Required configuration is provided through environment settings.
- Resource limits are documented or configured.
- Graceful shutdown works in the container.

### Concepts to learn
- Docker
- Multi-stage builds
- Container security
- Health checks
- Readiness checks
- Resource limits
- Production configuration

---

# Definition of Done — Every Issue

An issue is complete only when:

- [ ] The problem and its real-world impact are understood.
- [ ] Relevant existing code has been explored.
- [ ] The implementation is complete.
- [ ] Success cases are tested.
- [ ] Failure cases are tested.
- [ ] Boundary cases are tested.
- [ ] `go test ./...` passes.
- [ ] `go test -race ./...` passes for concurrency-related changes.
- [ ] No goroutine, database row, response body, or ticker is left unmanaged.
- [ ] The implementation's trade-offs and failure modes can be explained.
- [ ] Code review is complete.
- [ ] A meaningful Git commit has been created.

# Working Agreement

For each issue, follow this cycle:

```text
Understand
    |
    v
Explore the codebase
    |
    v
Design the solution
    |
    v
Implement
    |
    v
Test
    |
    v
Review
    |
    v
Commit
    |
    v
Next issue
```

## Learning principles

- Solve issues in order unless a dependency requires otherwise.
- Do not implement the entire backlog at once.
- Prefer understanding existing code before changing it.
- Avoid adding unnecessary frameworks or abstractions.
- Keep handlers thin and business rules in the service layer.
- Keep database-specific behaviour in the repository layer.
- Write tests alongside implementation.
- Explain the trade-offs behind important design decisions.
- Focus on production behaviour, not just making a happy-path demo work.

## Current position

**Start with Issue #1 — Correct Not-Found Handling.**

Complete its implementation, tests, review, and Git commit before moving to Issue #2.
