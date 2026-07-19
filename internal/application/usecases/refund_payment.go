package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/mp"
	"github.com/google/uuid"
)

type RefundPaymentUseCase struct {
	payments  repositories.PaymentRepository
	processed repositories.ProcessedEventRepository
	mp        mp.Client
}

func NewRefundPaymentUseCase(payments repositories.PaymentRepository, processed repositories.ProcessedEventRepository, mpClient mp.Client) *RefundPaymentUseCase {
	return &RefundPaymentUseCase{payments: payments, processed: processed, mp: mpClient}
}

// Handle consumes RefundPaymentCommand. Idempotent per event ID.
func (uc *RefundPaymentUseCase) Handle(ctx context.Context, ev messaging.Event) error {
	eventID, err := uuid.Parse(ev.EventID)
	if err != nil {
		return fmt.Errorf("invalid event id: %w", err)
	}
	if done, err := uc.processed.IsProcessed(ctx, eventID); err != nil {
		return err
	} else if done {
		return nil
	}

	var cmd events.RefundPaymentCommandPayload
	if err := unmarshalPayload(ev, &cmd); err != nil {
		return err
	}
	paymentID, err := uuid.Parse(cmd.PaymentID)
	if err != nil {
		return fmt.Errorf("invalid payment_id: %w", err)
	}

	payment, err := uc.payments.FindByID(ctx, paymentID)
	if err != nil {
		return err
	}

	if err := uc.mp.RefundPayment(ctx, cmd.MPPaymentID); err != nil {
		return err
	}
	if err := payment.Refund(); err != nil {
		return err
	}

	payload := events.PaymentRefundedPayload{
		PaymentID:  payment.ID.String(),
		OSID:       cmd.OSID,
		RefundedAt: time.Now().UTC().Format(time.RFC3339),
	}
	outEv, err := messaging.NewEvent(events.PaymentRefunded, ev.CorrelationID, ev.SagaID, payload)
	if err != nil {
		return err
	}
	if err := uc.payments.Save(ctx, payment, &outEv); err != nil {
		return err
	}
	return uc.processed.MarkProcessed(ctx, eventID)
}
