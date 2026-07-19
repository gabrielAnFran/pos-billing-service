// Package events centralizes the AMQP routing-key/event-name constants this
// service produces and consumes, so use cases and the worker/dispatcher don't
// hardcode strings independently.
package events

// Produced by this service.
const (
	BudgetGenerated  = "BudgetGenerated"
	BudgetApproved   = "BudgetApproved"
	BudgetRejected   = "BudgetRejected"
	PaymentConfirmed = "PaymentConfirmed"
	PaymentFailed    = "PaymentFailed"
	PaymentRefunded  = "PaymentRefunded"
	BudgetCancelled  = "BudgetCancelled"
)

// Consumed by this service (routing keys bound to billing-service.events.q).
const (
	GenerateBudgetCommand = "GenerateBudgetCommand"
	RequestPaymentCommand = "RequestPaymentCommand"
	RefundPaymentCommand  = "RefundPaymentCommand"
	CancelBudgetCommand   = "CancelBudgetCommand"
)

// ConsumedRoutingKeys is the full list bound on the worker queue.
var ConsumedRoutingKeys = []string{
	GenerateBudgetCommand,
	RequestPaymentCommand,
	RefundPaymentCommand,
	CancelBudgetCommand,
}

// Payload shapes for produced events.

type BudgetItemPayload struct {
	Description string `json:"description"`
	AmountCents int64  `json:"amount_cents"`
}

type BudgetGeneratedPayload struct {
	BudgetID    string              `json:"budget_id"`
	OSID        string              `json:"os_id"`
	AmountCents int64               `json:"amount_cents"`
	Currency    string              `json:"currency"`
	Items       []BudgetItemPayload `json:"items"`
}

type BudgetApprovedPayload struct {
	BudgetID   string `json:"budget_id"`
	OSID       string `json:"os_id"`
	ApprovedBy string `json:"approved_by"`
	ApprovedAt string `json:"approved_at"`
}

type BudgetRejectedPayload struct {
	BudgetID string `json:"budget_id"`
	OSID     string `json:"os_id"`
	Reason   string `json:"reason"`
}

type PaymentConfirmedPayload struct {
	PaymentID   string `json:"payment_id"`
	BudgetID    string `json:"budget_id"`
	OSID        string `json:"os_id"`
	MPPaymentID string `json:"mp_payment_id"`
	AmountCents int64  `json:"amount_cents"`
}

type PaymentFailedPayload struct {
	PaymentID string `json:"payment_id"`
	BudgetID  string `json:"budget_id"`
	OSID      string `json:"os_id"`
	Reason    string `json:"reason"`
}

type PaymentRefundedPayload struct {
	PaymentID  string `json:"payment_id"`
	OSID       string `json:"os_id"`
	RefundedAt string `json:"refunded_at"`
}

type BudgetCancelledPayload struct {
	BudgetID    string `json:"budget_id"`
	OSID        string `json:"os_id"`
	CancelledAt string `json:"cancelled_at"`
}

// Payload shapes for consumed commands.

type GenerateBudgetCommandPayload struct {
	OSID       string `json:"os_id"`
	CustomerID string `json:"customer_id"`
}

type RequestPaymentCommandPayload struct {
	BudgetID    string `json:"budget_id"`
	OSID        string `json:"os_id"`
	AmountCents int64  `json:"amount_cents"`
}

type RefundPaymentCommandPayload struct {
	PaymentID   string `json:"payment_id"`
	OSID        string `json:"os_id"`
	MPPaymentID string `json:"mp_payment_id"`
	Reason      string `json:"reason"`
}

type CancelBudgetCommandPayload struct {
	BudgetID string `json:"budget_id"`
	OSID     string `json:"os_id"`
	Reason   string `json:"reason"`
}
