package handlers

import (
	"errors"
	"net/http"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/presentation/dto"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PaymentHandler struct {
	payments repositories.PaymentRepository
}

func NewPaymentHandler(payments repositories.PaymentRepository) *PaymentHandler {
	return &PaymentHandler{payments: payments}
}

func (h *PaymentHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		dto.WriteProblem(c, http.StatusBadRequest, "bad-request", "Bad Request", "invalid payment id")
		return
	}
	payment, err := h.payments.FindByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			dto.WriteProblem(c, http.StatusNotFound, "not-found", "Not Found", "payment not found")
			return
		}
		dto.WriteProblem(c, http.StatusInternalServerError, "internal-error", "Internal Server Error", err.Error())
		return
	}
	c.JSON(http.StatusOK, toPaymentResponse(payment))
}

func toPaymentResponse(p *entities.Payment) dto.PaymentResponse {
	return dto.PaymentResponse{
		ID:             p.ID.String(),
		BudgetID:       p.BudgetID.String(),
		MPPreferenceID: p.MPPreferenceID,
		MPPaymentID:    p.MPPaymentID,
		AmountCents:    p.AmountCents,
		Status:         string(p.Status),
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
}
