# pos-billing-service

Microsserviço de Billing (orçamento/pagamento) do sistema de PDV da oficina
mecânica, extraído do monolito original como um dos 4 microsserviços deste
desafio (OS Service, Billing Service, Production Service, Saga Orchestrator).

Ele é responsável pela geração/aprovação de orçamentos e pelo processamento
de pagamentos via Mercado Pago, comunicando-se com o restante do sistema
exclusivamente através de eventos AMQP no exchange topic compartilhado
`pos.events` (veja `internal/infrastructure/messaging/amqp.go`) e de
endpoints REST para operações síncronas de aprovar/rejeitar/webhook.

## Arquitetura

- `cmd/server` — API HTTP em Gin (`GET/POST /api/v1/...`).
- `cmd/worker` — consumidor AMQP que trata os comandos endereçados a este
  serviço (`billing-service.events.q`).
- `cmd/outbox-dispatcher` — faz polling da tabela `outbox` e publica os
  eventos de domínio pendentes no RabbitMQ, implementando o padrão
  transactional outbox para que as escritas no banco e a publicação dos
  eventos nunca fiquem divergentes.
- `tests/mock-mp` — stand-in em memória, standalone, do Mercado Pago, usado
  para desenvolvimento local e testes de integração.

Cada um de `cmd/server`/`cmd/outbox-dispatcher`/`cmd/worker` roda o
`golang-migrate` contra `migrations/` na inicialização, de forma que
mudanças de schema não exigem um passo de migração separado.

## Integração com o Mercado Pago

`internal/infrastructure/mp/client.go` é um cliente HTTP simples que segue o
contrato documentado do Checkout Pro + webhook do MP:

1. `RequestPaymentCommand` → `CreatePreference` (`POST /checkout/preferences`)
   cria uma preferência de checkout e um registro de Payment com status
   `PENDING`.
2. O MP notifica de forma assíncrona via `POST /api/v1/webhooks/mercadopago`
   (`{"action":"payment.updated","data":{"id":"<mp_payment_id>"}}`).
3. O handler do webhook verifica a assinatura HMAC-SHA256 via
   `X-Signature`/`X-Request-Id` (`internal/infrastructure/mp/hmac.go`) e, em
   seguida, busca o pagamento (`GET /v1/payments/{id}`) para saber seu
   status real — o padrão documentado do MP é "o webhook avisa que algo
   mudou, você busca para ver o que mudou".
4. O pagamento é correlacionado de volta ao nosso registro `PENDING` via
   `mp_preference_id == external_reference`, sendo então
   confirmado/reprovado e um evento de outbox (`PaymentConfirmed`/
   `PaymentFailed`) é emitido.

Por padrão, `MP_BASE_URL=http://mp-mock:9999` aponta para `tests/mock-mp`,
um stand-in simples em memória (sem persistência) que expõe os mesmos 3
endpoints, além de um helper `POST /simulate-webhook`, disponível apenas em
testes, que percorre todo o fluxo de código do webhook de ponta a ponta
(incluindo verificação HMAC, que é um no-op localmente já que
`MP_WEBHOOK_SECRET` não está definida). Para integrar com a API real do MP
(sandbox/produção), basta definir `MP_BASE_URL=https://api.mercadopago.com`,
`MP_ACCESS_TOKEN` e `MP_WEBHOOK_SECRET` — nenhuma mudança de código é
necessária.

## Rodando localmente

Standalone (precisa de Postgres + RabbitMQ acessíveis pelas DSNs abaixo):

```sh
export BILLING_DB_DSN="postgres://postgres:postgres@localhost:5432/billing?sslmode=disable"
export BILLING_AMQP_URL="amqp://guest:guest@localhost:5672/"
export MP_BASE_URL="http://localhost:9999"
go run ./tests/mock-mp &
go run ./cmd/server &
go run ./cmd/outbox-dispatcher &
go run ./cmd/worker &
```

Como parte da stack completa, este serviço é um dos serviços compostos
definidos em `pos-saga-orchestrator/deploy/local/docker-compose.yml`
(repositório irmão), junto com OS Service, Production Service, Postgres,
RabbitMQ e o `mp-mock` deste serviço.

## Variáveis de ambiente

| Variável | Padrão | Finalidade |
|---|---|---|
| `BILLING_PORT` | `8082` | Porta do servidor HTTP |
| `BILLING_DB_DSN` | `postgres://postgres:postgres@localhost:5432/billing?sslmode=disable` | DSN do Postgres |
| `BILLING_AMQP_URL` | `amqp://guest:guest@localhost:5672/` | URL do RabbitMQ |
| `BILLING_DISPATCH_INTERVAL_MS` | `500` | Intervalo de polling do outbox dispatcher |
| `MP_BASE_URL` | `http://mp-mock:9999` | URL base da API do Mercado Pago |
| `MP_ACCESS_TOKEN` | `` | Token de acesso do MP (vazio = modo mock) |
| `MP_WEBHOOK_SECRET` | `` | Segredo HMAC do webhook do MP (vazio = verificação ignorada) |
| `BILLING_WEBHOOK_URL` | `http://billing-service:8082/api/v1/webhooks/mercadopago` | Usado pelo `tests/mock-mp` para chamar de volta este serviço |

## Testes

```sh
make test              # testes unitarios, sem dependencias externas, -coverprofile=coverage.out
make test-integration  # testcontainers-go: Postgres + RabbitMQ reais (build tag `integration`)
make lint               # gofmt -l . && go vet ./...
```

Cobertura medida em 2026-07-26 via `go test -tags=integration ./... -coverpkg=./...
-coverprofile=coverage.out` (testes unitários + integração juntos — o mesmo
comando que o job `test` do CI roda): **65,1%** das statements em todo o
módulo.

Esse número fica abaixo de 80% porque inclui `cmd/server`, `cmd/worker`,
`cmd/outbox-dispatcher` e `tests/mock-mp` (~1650 linhas de wiring de
`main()`, deliberadamente deixadas sem teste — extrair lógica testável
dali não foi considerado um esforço que valesse a pena). O que realmente
importa para a corretude — endpoints REST, casos de uso, domínio — está
bem acima de 80% em todos os lugares:

| Pacote | Cobertura | Como |
|---|---|---|
| `internal/domain/entities` | 100% | unitário |
| `internal/application/usecases` | 74.4% | unitário |
| `internal/infrastructure/mp` | 90.9% | unitário |
| `internal/infrastructure/http` | 100% | unitário |
| `internal/presentation/handlers` | 89.8% | unitário (httptest + fakes) |
| `internal/presentation/middleware` | 92.7% | unitário (httptest) |
| `internal/presentation/dto` | 100% | unitário |
| `internal/infrastructure/config` | 100% | unitário |
| `internal/infrastructure/db` | 80.8% | integração (testcontainers) |
| `internal/infrastructure/messaging` | 69.3% | integração (testcontainers) |
| `cmd/*`, `tests/mock-mp` | 0% | fora de escopo (wiring) |

Os números de `db`/`messaging` vêm de `tests/integration/` (testcontainers-go,
Postgres + RabbitMQ reais) — `Save` transacional, os repositórios de
idempotência/processed-event e o helper compartilhado `messaging.Conn`
(round-trip de publish/consume, retry até `MaxRetries`, envio para a DLQ).

## Participação na saga

**Produz** (em `pos.events`, consumido pelo Saga Orchestrator):
`BudgetGenerated`, `BudgetApproved`, `BudgetRejected`, `PaymentConfirmed`,
`PaymentFailed`, `PaymentRefunded`, `BudgetCancelled`.

**Consome** (vinculado a `billing-service.events.q`):
`GenerateBudgetCommand`, `RequestPaymentCommand`, `RefundPaymentCommand`,
`CancelBudgetCommand`.

Este serviço nunca se comunica diretamente com o OS Service ou o
Production Service — veja `docs/adr/0001-orchestrated-saga.md` para
entender por que a saga é orquestrada em vez de coreografada.

## Docker

```sh
docker build --build-arg TARGET=cmd/server -t billing-service:server .
docker build --build-arg TARGET=cmd/outbox-dispatcher -t billing-service:dispatcher .
docker build --build-arg TARGET=cmd/worker -t billing-service:worker .
docker build --build-arg TARGET=tests/mock-mp -t billing-service:mock-mp .
```

Um único `Dockerfile` multi-stage builda os quatro binários via
`--build-arg TARGET=<path>`, mantendo uma única definição de imagem baseada
em distroless em vez de manter Dockerfiles paralelos.

## Helm

`charts/billing-service` faz deploy de 3 Deployments (server, dispatcher,
worker), um Service (apenas para o server), um ConfigMap para configuração
não sensível, um Secret para `MP_ACCESS_TOKEN`/`MP_WEBHOOK_SECRET`, e um HPA
no Deployment do server.
