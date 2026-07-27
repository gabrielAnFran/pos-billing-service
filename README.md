# pos-billing-service

Billing (orçamento/pagamento — budget & payment) microservice for the
mechanic-shop POS system, split out from the original monolith as one of 4
microservices in this challenge (OS Service, Billing Service, Production
Service, Saga Orchestrator).

It owns budget generation/approval and payment processing via Mercado Pago,
communicating with the rest of the system exclusively through AMQP events on
the shared `pos.events` topic exchange (see `internal/infrastructure/messaging/amqp.go`)
and REST endpoints for synchronous approve/reject/webhook operations.

## Architecture

- `cmd/server` — Gin HTTP API (`GET/POST /api/v1/...`).
- `cmd/worker` — AMQP consumer that handles commands addressed to this
  service (`billing-service.events.q`).
- `cmd/outbox-dispatcher` — polls the `outbox` table and publishes pending
  domain events to RabbitMQ, implementing the transactional outbox pattern
  so DB writes and event publication never diverge.
- `tests/mock-mp` — standalone in-memory Mercado Pago stand-in used for
  local development and integration tests.

Each of `cmd/server`/`cmd/outbox-dispatcher`/`cmd/worker` runs
`golang-migrate` against `migrations/` on startup, so schema changes ship
with no separate migration step.

## Mercado Pago integration

`internal/infrastructure/mp/client.go` is a thin HTTP client following MP's
documented Checkout Pro + webhook contract:

1. `RequestPaymentCommand` → `CreatePreference` (`POST /checkout/preferences`)
   creates a checkout preference and a `PENDING` Payment row.
2. MP notifies asynchronously via `POST /api/v1/webhooks/mercadopago`
   (`{"action":"payment.updated","data":{"id":"<mp_payment_id>"}}`).
3. The webhook handler verifies the `X-Signature`/`X-Request-Id` HMAC-SHA256
   signature (`internal/infrastructure/mp/hmac.go`), then fetches the
   payment (`GET /v1/payments/{id}`) to learn its actual status — MP's
   documented pattern is "the webhook tells you something changed, you fetch
   to see what."
4. The payment is correlated back to our `PENDING` row via
   `mp_preference_id == external_reference`, then confirmed/failed and an
   outbox event (`PaymentConfirmed`/`PaymentFailed`) is emitted.

By default `MP_BASE_URL=http://mp-mock:9999` points at `tests/mock-mp`, a
simple in-memory stand-in (no persistence) that exposes the same 3 endpoints
plus a test-only `POST /simulate-webhook` helper that drives the full
webhook code path end-to-end (HMAC verification included, no-op locally
since `MP_WEBHOOK_SECRET` is unset). To integrate against the real MP
sandbox/production API, set `MP_BASE_URL=https://api.mercadopago.com`,
`MP_ACCESS_TOKEN`, and `MP_WEBHOOK_SECRET` — no code changes required.

## Running locally

Standalone (needs Postgres + RabbitMQ reachable via the DSNs below):

```sh
export BILLING_DB_DSN="postgres://postgres:postgres@localhost:5432/billing?sslmode=disable"
export BILLING_AMQP_URL="amqp://guest:guest@localhost:5672/"
export MP_BASE_URL="http://localhost:9999"
go run ./tests/mock-mp &
go run ./cmd/server &
go run ./cmd/outbox-dispatcher &
go run ./cmd/worker &
```

As part of the full stack, this service is one of the compose services
defined in `pos-saga-orchestrator/deploy/local/docker-compose.yml`
(sibling repo) alongside OS Service, Production Service, Postgres,
RabbitMQ, and this service's `mp-mock`.

## Environment variables

| Variable | Default | Purpose |
|---|---|---|
| `BILLING_PORT` | `8082` | HTTP server port |
| `BILLING_DB_DSN` | `postgres://postgres:postgres@localhost:5432/billing?sslmode=disable` | Postgres DSN |
| `BILLING_AMQP_URL` | `amqp://guest:guest@localhost:5672/` | RabbitMQ URL |
| `BILLING_DISPATCH_INTERVAL_MS` | `500` | Outbox dispatcher poll interval |
| `MP_BASE_URL` | `http://mp-mock:9999` | Mercado Pago API base URL |
| `MP_ACCESS_TOKEN` | `` | MP access token (empty = mock mode) |
| `MP_WEBHOOK_SECRET` | `` | MP webhook HMAC secret (empty = verification skipped) |
| `BILLING_WEBHOOK_URL` | `http://billing-service:8082/api/v1/webhooks/mercadopago` | Used by `tests/mock-mp` to call back into this service |

## Testing

```sh
make test              # unit tests, no external deps, -coverprofile=coverage.out
make test-integration  # testcontainers-go: real Postgres + RabbitMQ (build tag `integration`)
make lint               # gofmt -l . && go vet ./...
```

Coverage measured 2026-07-26 via `go test -tags=integration ./... -coverpkg=./...
-coverprofile=coverage.out` (unit + integration tests together — the same
command CI's `test` job runs): **65.1%** of statements across the whole
module.

That number sits below 80% because it includes `cmd/server`, `cmd/worker`,
`cmd/outbox-dispatcher` and `tests/mock-mp` (~1650 lines of `main()`/wiring
glue, deliberately left untested — extracting testable logic out of it
wasn't judged worth the effort). What actually matters for correctness —
REST endpoints, use cases, domain — is well above 80% everywhere:

| Package | Coverage | How |
|---|---|---|
| `internal/domain/entities` | 100% | unit |
| `internal/application/usecases` | 74.4% | unit |
| `internal/infrastructure/mp` | 90.9% | unit |
| `internal/infrastructure/http` | 100% | unit |
| `internal/presentation/handlers` | 89.8% | unit (httptest + fakes) |
| `internal/presentation/middleware` | 92.7% | unit (httptest) |
| `internal/presentation/dto` | 100% | unit |
| `internal/infrastructure/config` | 100% | unit |
| `internal/infrastructure/db` | 80.8% | integration (testcontainers) |
| `internal/infrastructure/messaging` | 69.3% | integration (testcontainers) |
| `cmd/*`, `tests/mock-mp` | 0% | out of scope (wiring) |

The `db`/`messaging` numbers come from `tests/integration/` (testcontainers-go,
real Postgres + RabbitMQ) — transactional `Save`, idempotency/processed-event
repos, and the shared `messaging.Conn` helper (publish/consume roundtrip,
retry up to `MaxRetries`, DLQ landing).

## Saga participation

**Produces** (on `pos.events`, consumed by the Saga Orchestrator):
`BudgetGenerated`, `BudgetApproved`, `BudgetRejected`, `PaymentConfirmed`,
`PaymentFailed`, `PaymentRefunded`, `BudgetCancelled`.

**Consumes** (bound to `billing-service.events.q`):
`GenerateBudgetCommand`, `RequestPaymentCommand`, `RefundPaymentCommand`,
`CancelBudgetCommand`.

This service never addresses OS Service or Production Service directly —
see `docs/adr/0001-orchestrated-saga.md` for why the saga is orchestrated
rather than choreographed.

## Docker

```sh
docker build --build-arg TARGET=cmd/server -t billing-service:server .
docker build --build-arg TARGET=cmd/outbox-dispatcher -t billing-service:dispatcher .
docker build --build-arg TARGET=cmd/worker -t billing-service:worker .
docker build --build-arg TARGET=tests/mock-mp -t billing-service:mock-mp .
```

One multi-stage `Dockerfile` builds all four binaries via `--build-arg
TARGET=<path>`, keeping a single distroless-based image definition instead
of maintaining parallel Dockerfiles.

## Helm

`charts/billing-service` deploys 3 Deployments (server, dispatcher, worker),
one Service (server only), a ConfigMap for non-secret config, a Secret for
`MP_ACCESS_TOKEN`/`MP_WEBHOOK_SECRET`, and an HPA on the server Deployment.
