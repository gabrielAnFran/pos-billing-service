// Command mock-mp is a standalone in-memory stand-in for the Mercado Pago
// API, used for local docker-compose runs and integration tests. It is a
// separate binary from the billing service.
package main

import (
	"bytes"
	"encoding/json"
	"log"
	"log/slog"
	"net/http"
	"os"
	"sync"

	"github.com/google/uuid"
)

type paymentRecord struct {
	Status            string
	ExternalReference string
}

type server struct {
	mu         sync.Mutex
	prefStatus map[string]string // preference_id -> status ("approved"/"rejected")
	payments   map[string]paymentRecord
	webhookURL string
}

func newServer(webhookURL string) *server {
	return &server{
		prefStatus: map[string]string{},
		payments:   map[string]paymentRecord{},
		webhookURL: webhookURL,
	}
}

type createPreferenceRequest struct {
	ExternalReference string `json:"external_reference"`
}

func (s *server) createPreference(w http.ResponseWriter, r *http.Request) {
	var req createPreferenceRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	id := uuid.New().String()
	s.mu.Lock()
	s.prefStatus[id] = "pending"
	s.mu.Unlock()

	writeJSON(w, http.StatusCreated, map[string]string{
		"id":         id,
		"init_point": "http://mp-mock:9999/checkout/" + id,
	})
}

func (s *server) refundPayment(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "refunded"})
}

func (s *server) getPayment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	rec, ok := s.payments[id]
	s.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"id":                 id,
		"status":             rec.Status,
		"external_reference": rec.ExternalReference,
	})
}

type simulateWebhookRequest struct {
	PreferenceID string `json:"preference_id"`
	Status       string `json:"status"`
}

type mpWebhookBody struct {
	Action string `json:"action"`
	Data   struct {
		ID string `json:"id"`
	} `json:"data"`
}

func (s *server) simulateWebhook(w http.ResponseWriter, r *http.Request) {
	var req simulateWebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mpPaymentID := uuid.New().String()
	s.mu.Lock()
	s.prefStatus[req.PreferenceID] = req.Status
	s.payments[mpPaymentID] = paymentRecord{Status: req.Status, ExternalReference: req.PreferenceID}
	s.mu.Unlock()

	body := mpWebhookBody{Action: "payment.updated"}
	body.Data.ID = mpPaymentID
	b, _ := json.Marshal(body)

	resp, err := http.Post(s.webhookURL, "application/json", bytes.NewReader(b))
	if err != nil {
		slog.Error("failed to call billing webhook", "error", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	writeJSON(w, http.StatusOK, map[string]string{"mp_payment_id": mpPaymentID, "webhook_status": resp.Status})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func main() {
	port := os.Getenv("MOCK_MP_PORT")
	if port == "" {
		port = "9999"
	}
	webhookURL := os.Getenv("BILLING_WEBHOOK_URL")
	if webhookURL == "" {
		webhookURL = "http://billing-service:8082/api/v1/webhooks/mercadopago"
	}

	s := newServer(webhookURL)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /checkout/preferences", s.createPreference)
	mux.HandleFunc("POST /v1/payments/{id}/refunds", s.refundPayment)
	mux.HandleFunc("GET /v1/payments/{id}", s.getPayment)
	mux.HandleFunc("POST /simulate-webhook", s.simulateWebhook)

	slog.Info("mock-mp listening", "port", port, "webhook_url", webhookURL)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
