# topup-lab

A small Go service for buying game top-ups. You create an order (idempotently), the service
initiates a payment with a provider, and you can list orders with pagination.

It exists as a learning repo: the interesting part is correctness around payments — idempotency,
stable ordering under pagination, and concurrent duplicate requests — and the tests that prove it.

## Architecture

```
POST /orders ──▶ order/rest ──▶ order/app ──▶ order/store ──▶ PostgreSQL (orders)
                                    │
                                    └─▶ payment/port ──▶ payment/app ──▶ payment/store ──▶ PostgreSQL (payments)
                                                              │
                                                              └─▶ payment/adapter ──▶ payment provider (no-op stub)

GET /orders  ──▶ order/rest ──▶ order/app ──▶ order/store (ORDER BY id DESC, OFFSET/LIMIT)
```

| Path | What lives there |
| --- | --- |
| `cmd/http` | HTTP server wiring and graceful shutdown |
| `cmd/migration` | Creates or drops the tables: `init` / `drop` |
| `internal/order` | Order domain: `app` (service), `rest` (handlers), `store` (SQL), `port` (payment seam) |
| `internal/payment` | Payment domain: `app`, `store`, `adapter` (provider stub), `rest` (webhook stub, 501) |
| `internal/platform` | Postgres wrapper, HTTP response envelope, config loader |
| `it/order` | Integration tests (build tag `integration`) against real PostgreSQL |
| `e2e/scripts` | hurl request files |
| `infrastructure` | `docker compose` file for PostgreSQL 18 |

## Configuration

| Env | Default | Meaning |
| --- | --- | --- |
| `DB_HOST` | — (required) | PostgreSQL connection string, e.g. `postgres://testing:***@localhost:5432/theproject?sslmode=disable` |
| `ADDR` | `:8080` | HTTP listen address |
| `SHUTDOWN_TIMEOUT` | `10s` | How long in-flight requests may finish after SIGTERM/SIGINT |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |

Loaded and validated in `internal/platform/config`; the process refuses to start with a missing `DB_HOST`.

## API

### `POST /orders`

Headers: `X-Idempotency-Key` (required), `Content-Type: application/json`

```json
{ "game_id": 2, "amount": 2000 }
```

- `200` — `{ "code": "OK", "message": "order created", "data": <order id> }`
- `400` — missing `X-Idempotency-Key` or invalid JSON
- `409` — the same idempotency key was used with a different body (`game_id` / `amount`)

The same key with the same body returns the existing order id and does not create a second order or payment.

### `GET /orders?page=1&size=10`

```json
{ "code": "OK", "message": "success", "data": {
    "items": [ { "id": 3, "status": "PENDING", "created_at": "...", "updated_at": null } ],
    "meta_data": { "page": 1, "size": 10, "total_page": 1, "total_size": 3 } } }
```

Newest first (`ORDER BY id DESC`). Values below 1 are normalised to 1.

### Ops endpoints

| Endpoint | Returns |
| --- | --- |
| `GET /healthz` | `200 {"status":"ok"}` while the process is up |
| `GET /readyz` | `200 {"status":"ready"}` when PostgreSQL answers a ping within 2s, else `503 {"status":"unavailable"}` |
| `GET /metrics` | Prometheus text format: `http_requests_total{method,status}`, `http_requests_in_flight`, `process_uptime_seconds` |

`GET /hello` is a small legacy ping. `POST /webhooks/payment` is a placeholder that returns `501`.

## Running locally

```sh
make test.setup.up                       # starts postgres:18 on localhost:5432
export DB_HOST='postgres://testing:***@localhost:5432/theproject?sslmode=disable'
go run ./cmd/migration init              # create tables
make run-dev                             # serves on :8080
```

Or the whole stack in Docker (app image + Postgres + a one-shot migration container
that must succeed before the app starts):

```sh
make stack.up        # docker compose up -d --build  -> :8080, /healthz, /readyz, /metrics
make stack.logs      # follow app logs (JSON)
make stack.down
```

The image (`infrastructure/Dockerfile`) is a two-stage build: `golang:1.27` compiles both
binaries statically (`CGO_ENABLED=0`), runtime is `gcr.io/distroless/static-debian12:nonroot`
with `/server` (HTTP) and `/migrate` (`init` / `drop`). Compose passes
`DB_HOST=postgres://…@postgres:5432/…` and waits on `postgres` healthy and `migrate` completing.

## Tests

```sh
make test.unit               # go test -race ./...            (no database needed)
make test.integration        # spins up postgres, runs it/ with -race, always tears down
make test.integration.debug  # same, verbose
make lint                    # golangci-lint run (config in .golangci.yml)
make vet                     # go vet ./...
make e2e                     # hurl --test e2e/scripts/*.hurl (needs a running server and hurl installed)
```

## CI

`.github/workflows/ci.yml` runs on every pull request and push to `main`, two jobs:

- **lint-and-unit** — `gofmt -l` must be empty, `go vet ./...`, `golangci-lint run`
  (v2.16.0, same config as local), `go test -race ./...`.
- **integration** — Postgres 18 as a service container with a health check, then
  `go test -tags=integration -race -count=1 ./it/...` with the same `POSTGRES_*` env the
  Makefile uses.

## Design decisions

- **Idempotency.** `orders` has `UNIQUE (user_id, idempotency_key)` and inserts with
  `ON CONFLICT DO NOTHING`. When the insert did not happen, the stored order is compared with
  the request (`Amount` + `GameID`); equal means retry → return the existing order, different
  means conflict → `409`.
- **One payment per order.** `payments` has `UNIQUE (user_id, order_id)`. `CreatePayment`
  inserts `INIT`, calls the provider, then updates the row to `PENDING` with the provider
  reference; the `ON CONFLICT DO UPDATE ... WHERE provider_ref IS NULL AND status = 'INIT'`
  clause guarantees only one caller ever reaches the provider.
- **Concurrency.** Both properties are proven under load in
  `it/order/integration_test.go`: 100 goroutines with the same idempotency key and same body
  must yield exactly 1 order, 1 payment and 1 provider call; with different bodies exactly
  1 succeeds and 99 get `409`.
- **Ordering.** `GET /orders` uses `ORDER BY id DESC` so pages partition the set and do not
  overlap. Offset pagination is fine at this size; keyset pagination (`WHERE id < cursor`) is
  the next step if the table grows.
- **Config.** `internal/platform/config` is the only place reading the environment.
- **HTTP server limits.** `ReadHeaderTimeout` 5s, `ReadTimeout` 10s, `WriteTimeout` 15s,
  `IdleTimeout` 60s, set on the `http.Server` in `cmd/http/main.go`.
- **Logging.** `internal/platform/logging` wraps `zerolog`; records are JSON lines on stdout.
  Every request gets a `request_id` (chi `RequestID`, honours an incoming `X-Request-Id`),
  and the request logger emits one line per request — `method`, `path`, `status`, `bytes`,
  `duration_ms`, `request_id` — at info, warn for 4xx and error for 5xx. Handler and service
  logs use `logging.FromContext(ctx)` so they carry the same `request_id`. Handler panics are
  caught by `middleware.Recoverer`: logged at error with `panic` and `stack`, returned as a
  JSON 500 instead of a dropped connection.
- **Metrics.** `internal/platform/http/metrics` is a deliberately small in-process registry
  (no client library): a request counter by method/status, an in-flight gauge and uptime,
  rendered in Prometheus text format at `GET /metrics`.

## Known limitations

- **Single user.** There is no authentication yet; the order service writes orders for a
  hard-coded `singleUserID = 12` (`internal/order/app/app.go`). `user_id` is already carried in
  the schema and queries.
- **Provider failure leaves the payment in `INIT`.** If `InitiatePayment` returns an error the
  row stays `INIT`, and a retry of the same idempotency key returns `nil` from `CreatePayment`
  without re-attempting it. No reconciliation or retry worker exists yet.
- `payment/app` has `ProcessPayment` / `PaymentList` stubs returning `nil`; they are not wired
  to routes. The payment webhook handler returns `501`.
- `total_size` and the page items come from two separate queries (`CountOrders` and
  `FindOrders`), so under concurrent inserts the total can differ from the page contents.
- No request-body size limit yet. No tracing, no latency histograms — `/metrics` only has a
  request counter, in-flight gauge and uptime.
- The no-op payment provider (`payment/adapter`) always succeeds and ignores the amount.
- On init payment, if payment failed at the second insert (meant to update the payment status)
the error will be stored but not the refID returned by the payment gateway, causing dangling refID
but this dangling refID are expected to be handled by the payment gateway by using its expiry time
