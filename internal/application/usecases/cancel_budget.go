package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/google/uuid"
)

type CancelBudgetUseCase struct {
	budgets   repositories.BudgetRepository
	processed repositories.ProcessedEventRepository
}

func NewCancelBudgetUseCase(budgets repositories.BudgetRepository, processed repositories.ProcessedEventRepository) *CancelBudgetUseCase {
	return &CancelBudgetUseCase{budgets: budgets, processed: processed}
}

// Handle consumes CancelBudgetCommand. Idempotent per event ID.
func (uc *CancelBudgetUseCase) Handle(ctx context.Context, ev messaging.Event) error {
	eventID, err := uuid.Parse(ev.EventID)
	if err != nil {
		return fmt.Errorf("invalid event id: %w", err)
	}
	if done, err := uc.processed.IsProcessed(ctx, eventID); err != nil {
		return err
	} else if done {
		return nil
	}

	var cmd events.CancelBudgetCommandPayload
	if err := unmarshalPayload(ev, &cmd); err != nil {
		return err
	}
	budgetID, err := uuid.Parse(cmd.BudgetID)
	if err != nil {
		return fmt.Errorf("invalid budget_id: %w", err)
	}

	budget, err := uc.budgets.FindByID(ctx, budgetID)
	if err != nil {
		return err
	}
	if err := budget.Cancel(); err != nil {
		return err
	}

	payload := events.BudgetCancelledPayload{
		BudgetID:    budget.ID.String(),
		OSID:        cmd.OSID,
		CancelledAt: time.Now().UTC().Format(time.RFC3339),
	}
	outEv, err := messaging.NewEvent(events.BudgetCancelled, ev.CorrelationID, ev.SagaID, payload)
	if err != nil {
		return err
	}
	if err := uc.budgets.Save(ctx, budget, &outEv); err != nil {
		return err
	}
	return uc.processed.MarkProcessed(ctx, eventID)
}
