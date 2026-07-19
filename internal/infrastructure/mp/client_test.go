package mp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHTTPClient_CreatePreference(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/checkout/preferences", r.URL.Path)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "pref-1", "init_point": "http://x/checkout/pref-1"})
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.URL, "")
	id, url, err := c.CreatePreference(context.Background(), uuid.New(), 1000)
	require.NoError(t, err)
	assert.Equal(t, "pref-1", id)
	assert.Equal(t, "http://x/checkout/pref-1", url)
}

func TestHTTPClient_RefundPayment(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/payments/mp-1/refunds", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "refunded"})
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.URL, "token")
	err := c.RefundPayment(context.Background(), "mp-1")
	require.NoError(t, err)
}

func TestHTTPClient_GetPayment(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/payments/mp-1", r.URL.Path)
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "mp-1", "status": "approved", "external_reference": "pref-1"})
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.URL, "")
	status, extRef, err := c.GetPayment(context.Background(), "mp-1")
	require.NoError(t, err)
	assert.Equal(t, "approved", status)
	assert.Equal(t, "pref-1", extRef)
}

func TestHTTPClient_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.URL, "")
	_, _, err := c.CreatePreference(context.Background(), uuid.New(), 1000)
	assert.Error(t, err)
}
