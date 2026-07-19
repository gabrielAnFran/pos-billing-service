package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port               string
	DBDSN              string
	AMQPURL            string
	DispatchIntervalMS int
	MPBaseURL          string
	MPAccessToken      string
	MPWebhookSecret    string
	BillingWebhookURL  string
}

func Load() Config {
	return Config{
		Port:               getEnv("BILLING_PORT", "8082"),
		DBDSN:              getEnv("BILLING_DB_DSN", "postgres://postgres:postgres@localhost:5432/billing?sslmode=disable"),
		AMQPURL:            getEnv("BILLING_AMQP_URL", "amqp://guest:guest@localhost:5672/"),
		DispatchIntervalMS: getEnvInt("BILLING_DISPATCH_INTERVAL_MS", 500),
		MPBaseURL:          getEnv("MP_BASE_URL", "http://mp-mock:9999"),
		MPAccessToken:      getEnv("MP_ACCESS_TOKEN", ""),
		MPWebhookSecret:    getEnv("MP_WEBHOOK_SECRET", ""),
		BillingWebhookURL:  getEnv("BILLING_WEBHOOK_URL", "http://billing-service:8082/api/v1/webhooks/mercadopago"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
