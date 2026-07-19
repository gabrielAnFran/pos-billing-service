package http

import (
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/presentation/handlers"
	"github.com/gabrielAnFran/pos-billing-service/internal/presentation/middleware"
	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Budget  *handlers.BudgetHandler
	Payment *handlers.PaymentHandler
	Webhook *handlers.WebhookHandler
	Health  *handlers.HealthHandler
}

func NewRouter(h Handlers, idempotencyRepo repositories.IdempotencyRepository) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Recovery(), middleware.CorrelationID(), middleware.Logging())

	r.GET("/api/v1/healthz", h.Health.Healthz)
	r.GET("/api/v1/readyz", h.Health.Readyz)

	v1 := r.Group("/api/v1")
	v1.Use(middleware.Idempotency(idempotencyRepo))
	{
		v1.GET("/budgets/:id", h.Budget.Get)
		v1.POST("/budgets/:id/approve", h.Budget.Approve)
		v1.POST("/budgets/:id/reject", h.Budget.Reject)
		v1.POST("/webhooks/mercadopago", h.Webhook.MercadoPago)
		v1.GET("/payments/:id", h.Payment.Get)
	}

	return r
}
