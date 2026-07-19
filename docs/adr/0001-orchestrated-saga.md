# ADR 0001: Orchestrated Saga over Choreographed Saga

## Status
Accepted

## Context
The POS monolith is being split into 4 microservices (OS Service, Billing
Service, Production Service, Saga Orchestrator). Flows like "generate budget
→ approve → request payment → confirm payment → start production" span
multiple services and must be coordinated with compensation on failure
(e.g. a rejected budget or a failed payment must cancel the OS).

Two options were considered: a choreographed saga, where each service reacts
to events published by its peers, or an orchestrated saga, where a central
Saga Orchestrator service issues commands (`GenerateBudgetCommand`,
`RequestPaymentCommand`, ...) and reacts to the resulting domain events to
decide the next step or trigger compensation.

## Decision
Use an orchestrated saga. The Saga Orchestrator owns the state machine for
each business transaction; Billing Service (and its siblings) only know how
to react to the commands addressed to them and emit domain events describing
what happened — they have no knowledge of the overall flow.

## Rationale
- **Centralized audit log**: the orchestrator's saga state is a single place
  to see where a given order-of-service is in its lifecycle, which matters
  for a shop owner debugging "why is this budget stuck."
- **Simpler compensation**: rollback logic (e.g. cancel a budget if payment
  fails) lives in one place instead of being distributed across N services
  each guessing what to undo.
- **Decoupling**: Billing Service does not need to know about OS Service or
  Production Service's existence, only the shared event/command contract on
  `pos.events`/`pos.retry`. This keeps this service's test surface small and
  its ownership boundary clean for a 4-way team split.

## Consequences
- The orchestrator becomes a single point of coordination logic; it must be
  built carefully but that concentration is intentional at this scale.
- Billing Service consumes commands (`GenerateBudgetCommand`,
  `RequestPaymentCommand`, `RefundPaymentCommand`, `CancelBudgetCommand`) and
  produces events (`BudgetGenerated`, `BudgetApproved`, `BudgetRejected`,
  `PaymentConfirmed`, `PaymentFailed`, `PaymentRefunded`, `BudgetCancelled`)
  without ever addressing another service directly.
