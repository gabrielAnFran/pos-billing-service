package config

import "testing"

func TestLoad_Defaults(t *testing.T) {
	for _, k := range []string{
		"BILLING_PORT", "BILLING_DB_DSN", "BILLING_AMQP_URL", "BILLING_DISPATCH_INTERVAL_MS",
		"MP_BASE_URL", "MP_ACCESS_TOKEN", "MP_WEBHOOK_SECRET", "BILLING_WEBHOOK_URL",
	} {
		t.Setenv(k, "")
	}

	cfg := Load()

	if cfg.Port != "8082" {
		t.Errorf("Port = %q, want 8082", cfg.Port)
	}
	if cfg.DBDSN != "postgres://postgres:postgres@localhost:5432/billing?sslmode=disable" { //nolint:gosec // default DSN literal, not a credential
		t.Errorf("unexpected DBDSN default: %q", cfg.DBDSN)
	}
	if cfg.AMQPURL != "amqp://guest:guest@localhost:5672/" { //nolint:gosec // default AMQP URL literal, not a credential
		t.Errorf("unexpected AMQPURL default: %q", cfg.AMQPURL)
	}
	if cfg.DispatchIntervalMS != 500 {
		t.Errorf("DispatchIntervalMS = %d, want 500", cfg.DispatchIntervalMS)
	}
	if cfg.MPBaseURL != "http://mp-mock:9999" {
		t.Errorf("unexpected MPBaseURL default: %q", cfg.MPBaseURL)
	}
	if cfg.MPAccessToken != "" {
		t.Errorf("MPAccessToken = %q, want empty", cfg.MPAccessToken)
	}
	if cfg.MPWebhookSecret != "" {
		t.Errorf("MPWebhookSecret = %q, want empty", cfg.MPWebhookSecret)
	}
	if cfg.BillingWebhookURL != "http://billing-service:8082/api/v1/webhooks/mercadopago" {
		t.Errorf("unexpected BillingWebhookURL default: %q", cfg.BillingWebhookURL)
	}
}

func TestLoad_Overrides(t *testing.T) {
	t.Setenv("BILLING_PORT", "9090")
	t.Setenv("BILLING_DB_DSN", "postgres://custom")
	t.Setenv("BILLING_AMQP_URL", "amqp://custom")
	t.Setenv("BILLING_DISPATCH_INTERVAL_MS", "1000")
	t.Setenv("MP_BASE_URL", "http://custom-mp")
	t.Setenv("MP_ACCESS_TOKEN", "token-123")
	t.Setenv("MP_WEBHOOK_SECRET", "secret-123")
	t.Setenv("BILLING_WEBHOOK_URL", "http://custom-webhook")

	cfg := Load()

	if cfg.Port != "9090" {
		t.Errorf("Port = %q, want 9090", cfg.Port)
	}
	if cfg.DBDSN != "postgres://custom" {
		t.Errorf("DBDSN = %q, want postgres://custom", cfg.DBDSN)
	}
	if cfg.AMQPURL != "amqp://custom" {
		t.Errorf("AMQPURL = %q, want amqp://custom", cfg.AMQPURL)
	}
	if cfg.DispatchIntervalMS != 1000 {
		t.Errorf("DispatchIntervalMS = %d, want 1000", cfg.DispatchIntervalMS)
	}
	if cfg.MPBaseURL != "http://custom-mp" {
		t.Errorf("MPBaseURL = %q, want http://custom-mp", cfg.MPBaseURL)
	}
	if cfg.MPAccessToken != "token-123" {
		t.Errorf("MPAccessToken = %q, want token-123", cfg.MPAccessToken)
	}
	if cfg.MPWebhookSecret != "secret-123" {
		t.Errorf("MPWebhookSecret = %q, want secret-123", cfg.MPWebhookSecret)
	}
	if cfg.BillingWebhookURL != "http://custom-webhook" {
		t.Errorf("BillingWebhookURL = %q, want http://custom-webhook", cfg.BillingWebhookURL)
	}
}

func TestLoad_InvalidIntFallsBackToDefault(t *testing.T) {
	t.Setenv("BILLING_DISPATCH_INTERVAL_MS", "not-a-number")

	cfg := Load()

	if cfg.DispatchIntervalMS != 500 {
		t.Errorf("DispatchIntervalMS = %d, want default 500 on invalid input", cfg.DispatchIntervalMS)
	}
}
