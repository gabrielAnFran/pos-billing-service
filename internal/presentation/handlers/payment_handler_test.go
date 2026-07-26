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
)

type fakePaymentRepo struct {
	payments map[uuid.UUID]*entities.Payment
}

func (r *fakePaymentRepo) Save(_ context.Context, p *entities.Payment, _ *messaging.Event) error {
	cp := *p
	r.payments[p.ID] = &cp
	return nil
}

func (r *fakePaymentRepo) FindByID(_ context.Context, id uuid.UUID) (*entities.Payment, error) {
	p, ok := r.payments[id]
	if !ok {
		return nil, repositories.ErrNotFound
	}
	cp := *p
	return &cp, nil
}

func (r *fakePaymentRepo) FindByPreferenceID(_ context.Context, preferenceID string) (*entities.Payment, error) {
	for _, p := range r.payments {
		if p.MPPreferenceID == preferenceID {
			cp := *p
			return &cp, nil
		}
	}
	return nil, repositories.ErrNotFound
}

func TestPaymentHandler_Get_Found(t *testing.T) {
	gin.SetMode(gin.TestMode)
	p := entities.NewPayment(uuid.New(), 100, "pref-1")
	repo := &fakePaymentRepo{payments: map[uuid.UUID]*entities.Payment{p.ID: p}}
	h := NewPaymentHandler(repo)

	r := gin.New()
	r.GET("/payments/:id", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/payments/"+p.ID.String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPaymentHandler_Get_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &fakePaymentRepo{payments: map[uuid.UUID]*entities.Payment{}}
	h := NewPaymentHandler(repo)

	r := gin.New()
	r.GET("/payments/:id", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/payments/"+uuid.NewString(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestPaymentHandler_Get_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &fakePaymentRepo{payments: map[uuid.UUID]*entities.Payment{}}
	h := NewPaymentHandler(repo)

	r := gin.New()
	r.GET("/payments/:id", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/payments/not-a-uuid", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

type erroringPaymentRepo struct{}

func (erroringPaymentRepo) Save(_ context.Context, _ *entities.Payment, _ *messaging.Event) error {
	return assert.AnError
}

func (erroringPaymentRepo) FindByID(_ context.Context, _ uuid.UUID) (*entities.Payment, error) {
	return nil, assert.AnError
}

func (erroringPaymentRepo) FindByPreferenceID(_ context.Context, _ string) (*entities.Payment, error) {
	return nil, assert.AnError
}

func TestPaymentHandler_Get_InternalError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewPaymentHandler(erroringPaymentRepo{})

	r := gin.New()
	r.GET("/payments/:id", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/payments/"+uuid.NewString(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
