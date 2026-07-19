package usecases

import (
	"context"
	"fmt"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/mp"
)

type HandleMPWebhookUseCase struct {
	payments repositories.PaymentRepository
	budgets  repositories.BudgetRepository
	mp       mp.Client
}

func NewHandleMPWebhookUseCase(payments repositories.PaymentRepository, budgets repositories.BudgetRepository, mpClient mp.Client) *HandleMPWebhookUseCase {
	return &HandleMPWebhookUseCase{payments: payments, budgets: budgets, mp: mpClient}
}

// Handle processes a Mercado Pago webhook notification: it fetches the
// payment by mp_payment_id (per MP's pattern of "you get notified, then you
// fetch"), correlates it to our PENDING Payment row via mp_preference_id
// (== external_reference), and transitions accordingly.
func (uc *HandleMPWebhookUseCase) Handle(ctx context.Context, mpPaymentID, correlationID string) error {
	status, externalReference, err := uc.mp.GetPayment(ctx, mpPaymentID)
	if err != nil {
		return fmt.Errorf("fetch mp payment: %w", err)
	}

	payment, err := uc.payments.FindByPreferenceID(ctx, externalReference)
	if err != nil {
		return fmt.Errorf("find payment by preference %s: %w", externalReference, err)
	}

	budget, err := uc.budgets.FindByID(ctx, payment.BudgetID)
	if err != nil {
		return fmt.Errorf("find budget: %w", err)
	}

	var outEv messaging.Event
	if status == "approved" {
		if err := payment.Confirm(mpPaymentID); err != nil {
			return err
		}
		payload := events.PaymentConfirmedPayload{
			PaymentID:   payment.ID.String(),
			BudgetID:    payment.BudgetID.String(),
			OSID:        budget.OSID.String(),
			MPPaymentID: mpPaymentID,
			AmountCents: payment.AmountCents,
		}
		outEv, err = messaging.NewEvent(events.PaymentConfirmed, correlationID, "", payload)
	} else {
		if ferr := payment.Fail(mpPaymentID); ferr != nil {
			return ferr
		}
		payload := events.PaymentFailedPayload{
			PaymentID: payment.ID.String(),
			BudgetID:  payment.BudgetID.String(),
			OSID:      budget.OSID.String(),
			Reason:    fmt.Sprintf("mp payment status: %s", status),
		}
		outEv, err = messaging.NewEvent(events.PaymentFailed, correlationID, "", payload)
	}
	if err != nil {
		return err
	}

	return uc.payments.Save(ctx, payment, &outEv)
}
