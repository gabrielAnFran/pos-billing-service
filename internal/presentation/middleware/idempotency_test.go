package middleware

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeIdempotencyRepo struct {
	mu      sync.Mutex
	records map[string]*repositories.IdempotencyRecord
}

func newFakeIdempotencyRepo() *fakeIdempotencyRepo {
	return &fakeIdempotencyRepo{records: map[string]*repositories.IdempotencyRecord{}}
}

func (r *fakeIdempotencyRepo) Get(_ context.Context, key string) (*repositories.IdempotencyRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[key]
	if !ok {
		return nil, repositories.ErrNotFound
	}
	return rec, nil
}

func (r *fakeIdempotencyRepo) Save(_ context.Context, rec *repositories.IdempotencyRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records[rec.Key] = rec
	return nil
}

func newIdempotencyRouter(repo repositories.IdempotencyRepository, calls *int) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Idempotency(repo))
	r.POST("/x", func(c *gin.Context) {
		*calls++
		c.JSON(http.StatusCreated, gin.H{"call": *calls})
	})
	r.GET("/x", func(c *gin.Context) {
		*calls++
		c.JSON(http.StatusOK, gin.H{"call": *calls})
	})
	return r
}

func TestIdempotency_NewKeyStoresAndReturns(t *testing.T) {
	repo := newFakeIdempotencyRepo()
	calls := 0
	r := newIdempotencyRouter(repo, &calls)

	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"a":1}`))
	req.Header.Set(IdempotencyKeyHeader, "key-1")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Equal(t, 1, calls)

	rec, err := repo.Get(context.Background(), "key-1")
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, rec.StatusCode)
}

func TestIdempotency_SameKeySameBody_Replays(t *testing.T) {
	repo := newFakeIdempotencyRepo()
	calls := 0
	r := newIdempotencyRouter(repo, &calls)

	body := `{"a":1}`
	req1 := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	req1.Header.Set(IdempotencyKeyHeader, "key-2")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	require.Equal(t, http.StatusCreated, w1.Code)
	require.Equal(t, 1, calls)

	req2 := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	req2.Header.Set(IdempotencyKeyHeader, "key-2")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusCreated, w2.Code)
	assert.Equal(t, w1.Body.String(), w2.Body.String())
	assert.Equal(t, 1, calls, "handler must not be re-executed on replay")
}

func TestIdempotency_SameKeyDifferentBody_Conflict(t *testing.T) {
	repo := newFakeIdempotencyRepo()
	calls := 0
	r := newIdempotencyRouter(repo, &calls)

	req1 := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"a":1}`))
	req1.Header.Set(IdempotencyKeyHeader, "key-3")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	require.Equal(t, http.StatusCreated, w1.Code)

	req2 := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"a":2}`))
	req2.Header.Set(IdempotencyKeyHeader, "key-3")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusConflict, w2.Code)
	assert.Equal(t, 1, calls, "handler must not run for a conflicting replay")
}

func TestIdempotency_NoKeyHeader_PassesThrough(t *testing.T) {
	repo := newFakeIdempotencyRepo()
	calls := 0
	r := newIdempotencyRouter(repo, &calls)

	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Equal(t, 1, calls)
}

func TestIdempotency_GetRequest_PassesThrough(t *testing.T) {
	repo := newFakeIdempotencyRepo()
	calls := 0
	r := newIdempotencyRouter(repo, &calls)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set(IdempotencyKeyHeader, "key-4")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 1, calls)
	_, err := repo.Get(context.Background(), "key-4")
	assert.ErrorIs(t, err, repositories.ErrNotFound)
}

type erroringIdempotencyRepo struct{}

func (erroringIdempotencyRepo) Get(_ context.Context, _ string) (*repositories.IdempotencyRecord, error) {
	return nil, assert.AnError
}

func (erroringIdempotencyRepo) Save(_ context.Context, _ *repositories.IdempotencyRecord) error {
	return nil
}

func TestIdempotency_LookupError_Returns500(t *testing.T) {
	calls := 0
	r := newIdempotencyRouter(erroringIdempotencyRepo{}, &calls)

	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req.Header.Set(IdempotencyKeyHeader, "key-5")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, 0, calls)
}
