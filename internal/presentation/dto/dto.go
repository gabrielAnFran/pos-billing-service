package dto

import "time"

type BudgetItemDTO struct {
	Description string `json:"description"`
	AmountCents int64  `json:"amount_cents"`
}

type BudgetResponse struct {
	ID          string          `json:"id"`
	OSID        string          `json:"os_id"`
	AmountCents int64           `json:"amount_cents"`
	Currency    string          `json:"currency"`
	Items       []BudgetItemDTO `json:"items"`
	Status      string          `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type PaymentResponse struct {
	ID             string    `json:"id"`
	BudgetID       string    `json:"budget_id"`
	MPPreferenceID string    `json:"mp_preference_id,omitempty"`
	MPPaymentID    string    `json:"mp_payment_id,omitempty"`
	AmountCents    int64     `json:"amount_cents"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ApproveBudgetRequest struct {
	ApprovedBy string `json:"approved_by" binding:"required"`
}

type RejectBudgetRequest struct {
	Reason string `json:"reason" binding:"required"`
}

type MPWebhookRequest struct {
	Action string `json:"action"`
	Data   struct {
		ID string `json:"id"`
	} `json:"data"`
}
