package usecases

import (
	"context"
	"time"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/google/uuid"
)

type ApproveBudgetUseCase struct {
	budgets repositories.BudgetRepository
}

func NewApproveBudgetUseCase(budgets repositories.BudgetRepository) *ApproveBudgetUseCase {
	return &ApproveBudgetUseCase{budgets: budgets}
}

func (uc *ApproveBudgetUseCase) Handle(ctx context.Context, budgetID uuid.UUID, approvedBy, correlationID string) (*entities.Budget, error) {
	budget, err := uc.budgets.FindByID(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	if err := budget.Approve(); err != nil {
		return nil, err
	}

	payload := events.BudgetApprovedPayload{
		BudgetID:   budget.ID.String(),
		OSID:       budget.OSID.String(),
		ApprovedBy: approvedBy,
		ApprovedAt: time.Now().UTC().Format(time.RFC3339),
	}
	ev, err := messaging.NewEvent(events.BudgetApproved, correlationID, "", payload)
	if err != nil {
		return nil, err
	}
	if err := uc.budgets.Save(ctx, budget, &ev); err != nil {
		return nil, err
	}
	return budget, nil
}
