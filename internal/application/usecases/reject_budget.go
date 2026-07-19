package usecases

import (
	"context"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/google/uuid"
)

type RejectBudgetUseCase struct {
	budgets repositories.BudgetRepository
}

func NewRejectBudgetUseCase(budgets repositories.BudgetRepository) *RejectBudgetUseCase {
	return &RejectBudgetUseCase{budgets: budgets}
}

func (uc *RejectBudgetUseCase) Handle(ctx context.Context, budgetID uuid.UUID, reason, correlationID string) (*entities.Budget, error) {
	budget, err := uc.budgets.FindByID(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	if err := budget.Reject(); err != nil {
		return nil, err
	}

	payload := events.BudgetRejectedPayload{
		BudgetID: budget.ID.String(),
		OSID:     budget.OSID.String(),
		Reason:   reason,
	}
	ev, err := messaging.NewEvent(events.BudgetRejected, correlationID, "", payload)
	if err != nil {
		return nil, err
	}
	if err := uc.budgets.Save(ctx, budget, &ev); err != nil {
		return nil, err
	}
	return budget, nil
}
