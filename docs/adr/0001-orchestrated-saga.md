# ADR 0001: Saga Orquestrada em vez de Saga Coreografada

## Status
Aceito

## Contexto
O monolito do PDV está sendo dividido em 4 microsserviços (OS Service,
Billing Service, Production Service, Saga Orchestrator). Fluxos como "gerar
orçamento → aprovar → solicitar pagamento → confirmar pagamento → iniciar
produção" atravessam múltiplos serviços e precisam ser coordenados com
compensação em caso de falha (por exemplo, um orçamento rejeitado ou um
pagamento que falhou deve cancelar a OS).

Duas opções foram consideradas: uma saga coreografada, em que cada serviço
reage a eventos publicados por seus pares, ou uma saga orquestrada, em que
um serviço central Saga Orchestrator emite comandos (`GenerateBudgetCommand`,
`RequestPaymentCommand`, ...) e reage aos eventos de domínio resultantes
para decidir o próximo passo ou disparar a compensação.

## Decisão
Usar uma saga orquestrada. O Saga Orchestrator é dono da máquina de estados
de cada transação de negócio; o Billing Service (e seus irmãos) só sabem
reagir aos comandos endereçados a eles e emitir eventos de domínio
descrevendo o que aconteceu — eles não têm conhecimento do fluxo geral.

## Justificativa
- **Log de auditoria centralizado**: o estado da saga no orquestrador é um
  único lugar para ver em que ponto do ciclo de vida está uma determinada
  ordem de serviço, o que importa para o dono da oficina depurar "por que
  esse orçamento está travado".
- **Compensação mais simples**: a lógica de rollback (por exemplo, cancelar
  um orçamento se o pagamento falhar) fica em um único lugar em vez de
  distribuída entre N serviços, cada um tentando adivinhar o que desfazer.
- **Desacoplamento**: o Billing Service não precisa saber da existência do
  OS Service ou do Production Service, apenas do contrato compartilhado de
  eventos/comandos em `pos.events`/`pos.retry`. Isso mantém a superfície de
  testes deste serviço pequena e seu limite de responsabilidade bem
  definido para uma divisão de equipe em 4 partes.

## Consequências
- O orquestrador se torna um ponto único de lógica de coordenação; ele
  precisa ser construído com cuidado, mas essa concentração é intencional
  nesta escala.
- O Billing Service consome comandos (`GenerateBudgetCommand`,
  `RequestPaymentCommand`, `RefundPaymentCommand`, `CancelBudgetCommand`) e
  produz eventos (`BudgetGenerated`, `BudgetApproved`, `BudgetRejected`,
  `PaymentConfirmed`, `PaymentFailed`, `PaymentRefunded`, `BudgetCancelled`)
  sem nunca se comunicar diretamente com outro serviço.
