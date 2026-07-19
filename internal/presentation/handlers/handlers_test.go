package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeBudgetRepo struct {
	budgets map[uuid.UUID]*entities.Budget
}

func (r *fakeBudgetRepo) Save(_ context.Context, b *entities.Budget, _ *messaging.Event) error {
	cp := *b
	r.budgets[b.ID] = &cp
	return nil
}

func (r *fakeBudgetRepo) FindByID(_ context.Context, id uuid.UUID) (*entities.Budget, error) {
	b, ok := r.budgets[id]
	if !ok {
		return nil, repositories.ErrNotFound
	}
	cp := *b
	return &cp, nil
}

func TestBudgetHandler_Get_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{}}
	h := NewBudgetHandler(repo, nil, nil)

	r := gin.New()
	r.GET("/budgets/:id", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/budgets/"+uuid.NewString(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestBudgetHandler_Get_Found(t *testing.T) {
	gin.SetMode(gin.TestMode)
	b := entities.NewBudget(uuid.New(), []entities.BudgetItem{{Description: "x", AmountCents: 100}}, "BRL")
	repo := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{b.ID: b}}
	h := NewBudgetHandler(repo, nil, nil)

	r := gin.New()
	r.GET("/budgets/:id", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/budgets/"+b.ID.String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestBudgetHandler_Get_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{}}
	h := NewBudgetHandler(repo, nil, nil)

	r := gin.New()
	r.GET("/budgets/:id", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/budgets/not-a-uuid", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHealthHandler_Healthz(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHealthHandler(nil)

	r := gin.New()
	r.GET("/healthz", h.Healthz)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
}
