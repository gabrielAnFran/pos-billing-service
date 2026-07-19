package handlers

import (
	"net/http"

	"github.com/gabrielAnFran/pos-billing-service/internal/application/usecases"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/mp"
	"github.com/gabrielAnFran/pos-billing-service/internal/presentation/dto"
	"github.com/gabrielAnFran/pos-billing-service/internal/presentation/middleware"
	"github.com/gin-gonic/gin"
)

type WebhookHandler struct {
	webhook       *usecases.HandleMPWebhookUseCase
	webhookSecret string
}

func NewWebhookHandler(webhook *usecases.HandleMPWebhookUseCase, webhookSecret string) *WebhookHandler {
	return &WebhookHandler{webhook: webhook, webhookSecret: webhookSecret}
}

func (h *WebhookHandler) MercadoPago(c *gin.Context) {
	var body dto.MPWebhookRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		dto.WriteProblem(c, http.StatusBadRequest, "bad-request", "Bad Request", err.Error())
		return
	}

	xSignature := c.GetHeader("X-Signature")
	xRequestID := c.GetHeader("X-Request-Id")
	if !mp.VerifySignature(h.webhookSecret, xSignature, xRequestID, body.Data.ID) {
		dto.WriteProblem(c, http.StatusUnauthorized, "invalid-signature", "Unauthorized", "webhook signature verification failed")
		return
	}

	corrID := middleware.GetCorrelationID(c)
	if err := h.webhook.Handle(c.Request.Context(), body.Data.ID, corrID); err != nil {
		dto.WriteProblem(c, http.StatusInternalServerError, "internal-error", "Internal Server Error", err.Error())
		return
	}
	c.Status(http.StatusOK)
}
