package usecases

import (
	"context"
	"fmt"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/mp"
	"github.com/google/uuid"
)

type RequestPaymentUseCase struct {
	payments  repositories.PaymentRepository
	processed repositories.ProcessedEventRepository
	mp        mp.Client
}

func NewRequestPaymentUseCase(payments repositories.PaymentRepository, processed repositories.ProcessedEventRepository, mpClient mp.Client) *RequestPaymentUseCase {
	return &RequestPaymentUseCase{payments: payments, processed: processed, mp: mpClient}
}

// Handle consumes RequestPaymentCommand. Creates a preference with MP and a
// PENDING Payment row; no outbox event is emitted here, the flow continues
// asynchronously via the MP webhook.
func (uc *RequestPaymentUseCase) Handle(ctx context.Context, ev messaging.Event) error {
	eventID, err := uuid.Parse(ev.EventID)
	if err != nil {
		return fmt.Errorf("invalid event id: %w", err)
	}
	if done, err := uc.processed.IsProcessed(ctx, eventID); err != nil {
		return err
	} else if done {
		return nil
	}

	var cmd events.RequestPaymentCommandPayload
	if err := unmarshalPayload(ev, &cmd); err != nil {
		return err
	}
	budgetID, err := uuid.Parse(cmd.BudgetID)
	if err != nil {
		return fmt.Errorf("invalid budget_id: %w", err)
	}

	preferenceID, _, err := uc.mp.CreatePreference(ctx, budgetID, cmd.AmountCents)
	if err != nil {
		return err
	}

	payment := entities.NewPayment(budgetID, cmd.AmountCents, preferenceID)
	if err := uc.payments.Save(ctx, payment, nil); err != nil {
		return err
	}
	return uc.processed.MarkProcessed(ctx, eventID)
}
