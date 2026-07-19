// Package mp is a thin client for the Mercado Pago checkout/payments API.
// It targets the local mock server (tests/mock-mp) by default; swap
// MP_BASE_URL to point at the real MP sandbox/production API without code
// changes, since request/response shapes follow MP's documented contract.
package mp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// Client is the interface use cases depend on, so tests can fake it.
type Client interface {
	CreatePreference(ctx context.Context, budgetID uuid.UUID, amountCents int64) (preferenceID string, checkoutURL string, err error)
	RefundPayment(ctx context.Context, mpPaymentID string) error
	GetPayment(ctx context.Context, mpPaymentID string) (status string, externalReference string, err error)
}

type HTTPClient struct {
	baseURL     string
	accessToken string
	http        *http.Client
}

func NewHTTPClient(baseURL, accessToken string) *HTTPClient {
	return &HTTPClient{
		baseURL:     baseURL,
		accessToken: accessToken,
		http:        &http.Client{Timeout: 10 * time.Second},
	}
}

type preferenceRequest struct {
	Items []preferenceItem `json:"items"`
	// ExternalReference correlates the MP preference back to our budget.
	ExternalReference string `json:"external_reference"`
}

type preferenceItem struct {
	Title      string  `json:"title"`
	Quantity   int     `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
	CurrencyID string  `json:"currency_id"`
}

type preferenceResponse struct {
	ID        string `json:"id"`
	InitPoint string `json:"init_point"`
}

func (c *HTTPClient) CreatePreference(ctx context.Context, budgetID uuid.UUID, amountCents int64) (string, string, error) {
	body := preferenceRequest{
		Items: []preferenceItem{{
			Title:      "Orçamento " + budgetID.String(),
			Quantity:   1,
			UnitPrice:  float64(amountCents) / 100,
			CurrencyID: "BRL",
		}},
		ExternalReference: budgetID.String(),
	}
	var resp preferenceResponse
	if err := c.doJSON(ctx, http.MethodPost, "/checkout/preferences", body, &resp); err != nil {
		return "", "", err
	}
	return resp.ID, resp.InitPoint, nil
}

type refundResponse struct {
	Status string `json:"status"`
}

func (c *HTTPClient) RefundPayment(ctx context.Context, mpPaymentID string) error {
	var resp refundResponse
	path := fmt.Sprintf("/v1/payments/%s/refunds", mpPaymentID)
	return c.doJSON(ctx, http.MethodPost, path, nil, &resp)
}

type paymentResponse struct {
	ID                string `json:"id"`
	Status            string `json:"status"`
	ExternalReference string `json:"external_reference"`
}

func (c *HTTPClient) GetPayment(ctx context.Context, mpPaymentID string) (string, string, error) {
	var resp paymentResponse
	path := fmt.Sprintf("/v1/payments/%s", mpPaymentID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return "", "", err
	}
	return resp.Status, resp.ExternalReference, nil
}

func (c *HTTPClient) doJSON(ctx context.Context, method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.accessToken)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("mp: unexpected status %d: %s", resp.StatusCode, string(b))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
