package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gabrielAnFran/pos-billing-service/internal/application/usecases"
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
	saveErr error
}

func (r *fakeBudgetRepo) Save(_ context.Context, b *entities.Budget, _ *messaging.Event) error {
	if r.saveErr != nil {
		return r.saveErr
	}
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

func newBudgetHandlerWithRepo(repo *fakeBudgetRepo) *BudgetHandler {
	return NewBudgetHandler(repo, usecases.NewApproveBudgetUseCase(repo), usecases.NewRejectBudgetUseCase(repo))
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

func TestBudgetHandler_Approve_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	b := entities.NewBudget(uuid.New(), []entities.BudgetItem{{Description: "x", AmountCents: 100}}, "BRL")
	repo := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{b.ID: b}}
	h := newBudgetHandlerWithRepo(repo)

	r := gin.New()
	r.POST("/budgets/:id/approve", h.Approve)

	body, _ := json.Marshal(map[string]string{"approved_by": "manager-1"})
	req := httptest.NewRequest(http.MethodPost, "/budgets/"+b.ID.String()+"/approve", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "APPROVED", resp["status"])
}

func TestBudgetHandler_Approve_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{}}
	h := newBudgetHandlerWithRepo(repo)

	r := gin.New()
	r.POST("/budgets/:id/approve", h.Approve)

	body, _ := json.Marshal(map[string]string{"approved_by": "manager-1"})
	req := httptest.NewRequest(http.MethodPost, "/budgets/not-a-uuid/approve", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestBudgetHandler_Approve_MissingBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	b := entities.NewBudget(uuid.New(), []entities.BudgetItem{{Description: "x", AmountCents: 100}}, "BRL")
	repo := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{b.ID: b}}
	h := newBudgetHandlerWithRepo(repo)

	r := gin.New()
	r.POST("/budgets/:id/approve", h.Approve)

	req := httptest.NewRequest(http.MethodPost, "/budgets/"+b.ID.String()+"/approve", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestBudgetHandler_Approve_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{}}
	h := newBudgetHandlerWithRepo(repo)

	r := gin.New()
	r.POST("/budgets/:id/approve", h.Approve)

	body, _ := json.Marshal(map[string]string{"approved_by": "manager-1"})
	req := httptest.NewRequest(http.MethodPost, "/budgets/"+uuid.NewString()+"/approve", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestBudgetHandler_Approve_InvalidTransition(t *testing.T) {
	gin.SetMode(gin.TestMode)
	b := entities.NewBudget(uuid.New(), []entities.BudgetItem{{Description: "x", AmountCents: 100}}, "BRL")
	b.Status = entities.BudgetApproved
	repo := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{b.ID: b}}
	h := newBudgetHandlerWithRepo(repo)

	r := gin.New()
	r.POST("/budgets/:id/approve", h.Approve)

	body, _ := json.Marshal(map[string]string{"approved_by": "manager-1"})
	req := httptest.NewRequest(http.MethodPost, "/budgets/"+b.ID.String()+"/approve", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestBudgetHandler_Reject_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	b := entities.NewBudget(uuid.New(), []entities.BudgetItem{{Description: "x", AmountCents: 100}}, "BRL")
	repo := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{b.ID: b}}
	h := newBudgetHandlerWithRepo(repo)

	r := gin.New()
	r.POST("/budgets/:id/reject", h.Reject)

	body, _ := json.Marshal(map[string]string{"reason": "too expensive"})
	req := httptest.NewRequest(http.MethodPost, "/budgets/"+b.ID.String()+"/reject", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestBudgetHandler_Reject_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{}}
	h := newBudgetHandlerWithRepo(repo)

	r := gin.New()
	r.POST("/budgets/:id/reject", h.Reject)

	body, _ := json.Marshal(map[string]string{"reason": "x"})
	req := httptest.NewRequest(http.MethodPost, "/budgets/not-a-uuid/reject", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestBudgetHandler_Reject_MissingBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	b := entities.NewBudget(uuid.New(), []entities.BudgetItem{{Description: "x", AmountCents: 100}}, "BRL")
	repo := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{b.ID: b}}
	h := newBudgetHandlerWithRepo(repo)

	r := gin.New()
	r.POST("/budgets/:id/reject", h.Reject)

	req := httptest.NewRequest(http.MethodPost, "/budgets/"+b.ID.String()+"/reject", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestBudgetHandler_Reject_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{}}
	h := newBudgetHandlerWithRepo(repo)

	r := gin.New()
	r.POST("/budgets/:id/reject", h.Reject)

	body, _ := json.Marshal(map[string]string{"reason": "x"})
	req := httptest.NewRequest(http.MethodPost, "/budgets/"+uuid.NewString()+"/reject", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestBudgetHandler_Get_InternalError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &erroringBudgetRepo{}
	h := NewBudgetHandler(repo, nil, nil)

	r := gin.New()
	r.GET("/budgets/:id", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/budgets/"+uuid.NewString(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

type erroringBudgetRepo struct{}

func (erroringBudgetRepo) Save(_ context.Context, _ *entities.Budget, _ *messaging.Event) error {
	return assert.AnError
}

func (erroringBudgetRepo) FindByID(_ context.Context, _ uuid.UUID) (*entities.Budget, error) {
	return nil, assert.AnError
}
