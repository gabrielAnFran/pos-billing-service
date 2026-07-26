package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/gabrielAnFran/pos-billing-service/internal/presentation/handlers"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type fakeIdempotencyRepo struct{}

func (fakeIdempotencyRepo) Get(_ context.Context, _ string) (*repositories.IdempotencyRecord, error) {
	return nil, repositories.ErrNotFound
}

func (fakeIdempotencyRepo) Save(_ context.Context, _ *repositories.IdempotencyRecord) error {
	return nil
}

type emptyPaymentRepo struct{}

func (emptyPaymentRepo) Save(_ context.Context, _ *entities.Payment, _ *messaging.Event) error {
	return nil
}

func (emptyPaymentRepo) FindByID(_ context.Context, _ uuid.UUID) (*entities.Payment, error) {
	return nil, repositories.ErrNotFound
}

func (emptyPaymentRepo) FindByPreferenceID(_ context.Context, _ string) (*entities.Payment, error) {
	return nil, repositories.ErrNotFound
}

type emptyBudgetRepo struct{}

func (emptyBudgetRepo) Save(_ context.Context, _ *entities.Budget, _ *messaging.Event) error {
	return nil
}

func (emptyBudgetRepo) FindByID(_ context.Context, _ uuid.UUID) (*entities.Budget, error) {
	return nil, repositories.ErrNotFound
}

func TestNewRouter_WiresRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := Handlers{
		Budget:  handlers.NewBudgetHandler(emptyBudgetRepo{}, nil, nil),
		Payment: handlers.NewPaymentHandler(emptyPaymentRepo{}),
		Webhook: handlers.NewWebhookHandler(nil, ""),
		Health:  handlers.NewHealthHandler(nil),
	}
	r := NewRouter(h, fakeIdempotencyRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/healthz", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/budgets/not-a-uuid", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/payments/"+uuid.NewString(), nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
