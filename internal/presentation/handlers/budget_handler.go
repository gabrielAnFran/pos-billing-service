package handlers

import (
	"errors"
	"net/http"

	"github.com/gabrielAnFran/pos-billing-service/internal/application/usecases"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/presentation/dto"
	"github.com/gabrielAnFran/pos-billing-service/internal/presentation/middleware"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BudgetHandler struct {
	budgets repositories.BudgetRepository
	approve *usecases.ApproveBudgetUseCase
	reject  *usecases.RejectBudgetUseCase
}

func NewBudgetHandler(budgets repositories.BudgetRepository, approve *usecases.ApproveBudgetUseCase, reject *usecases.RejectBudgetUseCase) *BudgetHandler {
	return &BudgetHandler{budgets: budgets, approve: approve, reject: reject}
}

func (h *BudgetHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		dto.WriteProblem(c, http.StatusBadRequest, "bad-request", "Bad Request", "invalid budget id")
		return
	}
	budget, err := h.budgets.FindByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			dto.WriteProblem(c, http.StatusNotFound, "not-found", "Not Found", "budget not found")
			return
		}
		dto.WriteProblem(c, http.StatusInternalServerError, "internal-error", "Internal Server Error", err.Error())
		return
	}
	c.JSON(http.StatusOK, toBudgetResponse(budget))
}

func (h *BudgetHandler) Approve(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		dto.WriteProblem(c, http.StatusBadRequest, "bad-request", "Bad Request", "invalid budget id")
		return
	}
	var req dto.ApproveBudgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.WriteProblem(c, http.StatusBadRequest, "bad-request", "Bad Request", err.Error())
		return
	}
	corrID := middleware.GetCorrelationID(c)
	budget, err := h.approve.Handle(c.Request.Context(), id, req.ApprovedBy, corrID)
	if err != nil {
		writeBudgetError(c, err)
		return
	}
	c.JSON(http.StatusOK, toBudgetResponse(budget))
}

func (h *BudgetHandler) Reject(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		dto.WriteProblem(c, http.StatusBadRequest, "bad-request", "Bad Request", "invalid budget id")
		return
	}
	var req dto.RejectBudgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.WriteProblem(c, http.StatusBadRequest, "bad-request", "Bad Request", err.Error())
		return
	}
	corrID := middleware.GetCorrelationID(c)
	budget, err := h.reject.Handle(c.Request.Context(), id, req.Reason, corrID)
	if err != nil {
		writeBudgetError(c, err)
		return
	}
	c.JSON(http.StatusOK, toBudgetResponse(budget))
}

func writeBudgetError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repositories.ErrNotFound):
		dto.WriteProblem(c, http.StatusNotFound, "not-found", "Not Found", "budget not found")
	case errors.Is(err, entities.ErrInvalidBudgetTransition):
		dto.WriteProblem(c, http.StatusConflict, "invalid-transition", "Conflict", err.Error())
	default:
		dto.WriteProblem(c, http.StatusInternalServerError, "internal-error", "Internal Server Error", err.Error())
	}
}

func toBudgetResponse(b *entities.Budget) dto.BudgetResponse {
	items := make([]dto.BudgetItemDTO, 0, len(b.Items))
	for _, it := range b.Items {
		items = append(items, dto.BudgetItemDTO{Description: it.Description, AmountCents: it.AmountCents})
	}
	return dto.BudgetResponse{
		ID:          b.ID.String(),
		OSID:        b.OSID.String(),
		AmountCents: b.AmountCents,
		Currency:    b.Currency,
		Items:       items,
		Status:      string(b.Status),
		CreatedAt:   b.CreatedAt,
		UpdatedAt:   b.UpdatedAt,
	}
}
