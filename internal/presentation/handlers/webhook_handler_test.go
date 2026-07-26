package handlers

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gabrielAnFran/pos-billing-service/internal/application/usecases"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type fakeMPClient struct {
	status string
	extRef string
	err    error
}

func (c *fakeMPClient) CreatePreference(_ context.Context, _ uuid.UUID, _ int64) (string, string, error) {
	return "", "", nil
}

func (c *fakeMPClient) RefundPayment(_ context.Context, _ string) error {
	return nil
}

func (c *fakeMPClient) GetPayment(_ context.Context, _ string) (string, string, error) {
	if c.err != nil {
		return "", "", c.err
	}
	return c.status, c.extRef, nil
}

func signWebhook(secret, dataID, requestID, ts string) string {
	manifest := fmt.Sprintf("id:%s;request-id:%s;ts:%s;", dataID, requestID, ts)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(manifest))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestWebhookHandler_MercadoPago_EmptySecretBypassesSignature_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	b := entities.NewBudget(uuid.New(), []entities.BudgetItem{{Description: "x", AmountCents: 100}}, "BRL")
	budgets := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{b.ID: b}}
	p := entities.NewPayment(b.ID, b.AmountCents, "pref-1")
	payments := &fakePaymentRepo{payments: map[uuid.UUID]*entities.Payment{p.ID: p}}

	uc := usecases.NewHandleMPWebhookUseCase(payments, budgets, &fakeMPClient{status: "approved", extRef: "pref-1"})
	h := NewWebhookHandler(uc, "")

	r := gin.New()
	r.POST("/webhooks/mercadopago", h.MercadoPago)

	body, _ := json.Marshal(map[string]any{"action": "payment.updated", "data": map[string]string{"id": "mp-payment-1"}})
	req := httptest.NewRequest(http.MethodPost, "/webhooks/mercadopago", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestWebhookHandler_MercadoPago_ValidSignature_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := "s3cr3t"
	b := entities.NewBudget(uuid.New(), []entities.BudgetItem{{Description: "x", AmountCents: 100}}, "BRL")
	budgets := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{b.ID: b}}
	p := entities.NewPayment(b.ID, b.AmountCents, "pref-1")
	payments := &fakePaymentRepo{payments: map[uuid.UUID]*entities.Payment{p.ID: p}}

	uc := usecases.NewHandleMPWebhookUseCase(payments, budgets, &fakeMPClient{status: "approved", extRef: "pref-1"})
	h := NewWebhookHandler(uc, secret)

	r := gin.New()
	r.POST("/webhooks/mercadopago", h.MercadoPago)

	dataID := "mp-payment-1"
	requestID := "req-1"
	ts := "1700000000"
	v1 := signWebhook(secret, dataID, requestID, ts)

	body, _ := json.Marshal(map[string]any{"action": "payment.updated", "data": map[string]string{"id": dataID}})
	req := httptest.NewRequest(http.MethodPost, "/webhooks/mercadopago", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Signature", fmt.Sprintf("ts=%s,v1=%s", ts, v1))
	req.Header.Set("X-Request-Id", requestID)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestWebhookHandler_MercadoPago_InvalidSignature_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := "s3cr3t"
	budgets := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{}}
	payments := &fakePaymentRepo{payments: map[uuid.UUID]*entities.Payment{}}

	uc := usecases.NewHandleMPWebhookUseCase(payments, budgets, &fakeMPClient{})
	h := NewWebhookHandler(uc, secret)

	r := gin.New()
	r.POST("/webhooks/mercadopago", h.MercadoPago)

	body, _ := json.Marshal(map[string]any{"action": "payment.updated", "data": map[string]string{"id": "mp-payment-1"}})
	req := httptest.NewRequest(http.MethodPost, "/webhooks/mercadopago", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Signature", "ts=1700000000,v1=deadbeef")
	req.Header.Set("X-Request-Id", "req-1")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestWebhookHandler_MercadoPago_MalformedBody_BadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecases.NewHandleMPWebhookUseCase(&fakePaymentRepo{payments: map[uuid.UUID]*entities.Payment{}}, &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{}}, &fakeMPClient{})
	h := NewWebhookHandler(uc, "")

	r := gin.New()
	r.POST("/webhooks/mercadopago", h.MercadoPago)

	req := httptest.NewRequest(http.MethodPost, "/webhooks/mercadopago", bytes.NewReader([]byte("not-json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWebhookHandler_MercadoPago_UseCaseError_InternalError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	budgets := &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{}}
	payments := &fakePaymentRepo{payments: map[uuid.UUID]*entities.Payment{}}
	uc := usecases.NewHandleMPWebhookUseCase(payments, budgets, &fakeMPClient{status: "approved", extRef: "unknown-pref"})
	h := NewWebhookHandler(uc, "")

	r := gin.New()
	r.POST("/webhooks/mercadopago", h.MercadoPago)

	body, _ := json.Marshal(map[string]any{"action": "payment.updated", "data": map[string]string{"id": "mp-payment-1"}})
	req := httptest.NewRequest(http.MethodPost, "/webhooks/mercadopago", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
