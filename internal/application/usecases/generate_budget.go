package usecases

import (
	"context"
	"fmt"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/google/uuid"
)

type GenerateBudgetUseCase struct {
	budgets   repositories.BudgetRepository
	processed repositories.ProcessedEventRepository
}

func NewGenerateBudgetUseCase(budgets repositories.BudgetRepository, processed repositories.ProcessedEventRepository) *GenerateBudgetUseCase {
	return &GenerateBudgetUseCase{budgets: budgets, processed: processed}
}

// Handle consumes GenerateBudgetCommand. Idempotent per event ID.
func (uc *GenerateBudgetUseCase) Handle(ctx context.Context, ev messaging.Event) error {
	eventID, err := uuid.Parse(ev.EventID)
	if err != nil {
		return fmt.Errorf("invalid event id: %w", err)
	}
	if done, err := uc.processed.IsProcessed(ctx, eventID); err != nil {
		return err
	} else if done {
		return nil
	}

	var cmd events.GenerateBudgetCommandPayload
	if err := unmarshalPayload(ev, &cmd); err != nil {
		return err
	}
	osID, err := uuid.Parse(cmd.OSID)
	if err != nil {
		return fmt.Errorf("invalid os_id: %w", err)
	}

	items := naivePricing(osID)
	budget := entities.NewBudget(osID, items, "BRL")

	payload := events.BudgetGeneratedPayload{
		BudgetID:    budget.ID.String(),
		OSID:        budget.OSID.String(),
		AmountCents: budget.AmountCents,
		Currency:    budget.Currency,
		Items:       toItemPayloads(items),
	}
	outEv, err := messaging.NewEvent(events.BudgetGenerated, ev.CorrelationID, ev.SagaID, payload)
	if err != nil {
		return err
	}

	if err := uc.budgets.Save(ctx, budget, &outEv); err != nil {
		return err
	}
	return uc.processed.MarkProcessed(ctx, eventID)
}

func toItemPayloads(items []entities.BudgetItem) []events.BudgetItemPayload {
	out := make([]events.BudgetItemPayload, 0, len(items))
	for _, it := range items {
		out = append(out, events.BudgetItemPayload{Description: it.Description, AmountCents: it.AmountCents})
	}
	return out
}
