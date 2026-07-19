package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/presentation/dto"
	"github.com/gin-gonic/gin"
)

const IdempotencyKeyHeader = "Idempotency-Key"

type bodyRecorder struct {
	gin.ResponseWriter
	buf bytes.Buffer
}

func (w *bodyRecorder) Write(b []byte) (int, error) {
	w.buf.Write(b)
	return w.ResponseWriter.Write(b)
}

// Idempotency applies to POST/PATCH requests carrying an Idempotency-Key
// header: a repeated request with the same key and body replays the stored
// response instead of re-executing the handler.
func Idempotency(repo repositories.IdempotencyRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodPost && c.Request.Method != http.MethodPatch {
			c.Next()
			return
		}
		key := c.GetHeader(IdempotencyKeyHeader)
		if key == "" {
			c.Next()
			return
		}

		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			dto.WriteProblem(c, http.StatusBadRequest, "bad-request", "Bad Request", "could not read body")
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		hash := sha256.Sum256(bodyBytes)
		reqHash := hex.EncodeToString(hash[:])

		rec, err := repo.Get(c.Request.Context(), key)
		if err != nil && !errors.Is(err, repositories.ErrNotFound) {
			dto.WriteProblem(c, http.StatusInternalServerError, "internal-error", "Internal Server Error", "idempotency lookup failed")
			return
		}
		if rec != nil {
			if rec.RequestHash != reqHash {
				dto.WriteProblem(c, http.StatusConflict, "idempotency-key-conflict", "Idempotency Key Conflict", "key reused with a different request body")
				return
			}
			c.Header("Content-Type", "application/json")
			c.Data(rec.StatusCode, "application/json", rec.ResponseBody)
			c.Abort()
			return
		}

		rw := &bodyRecorder{ResponseWriter: c.Writer}
		c.Writer = rw
		c.Next()

		if c.IsAborted() && rw.buf.Len() == 0 {
			return
		}

		respBody := rw.buf.Bytes()
		if !json.Valid(respBody) {
			return
		}
		_ = repo.Save(c.Request.Context(), &repositories.IdempotencyRecord{
			Key:          key,
			RequestHash:  reqHash,
			ResponseBody: respBody,
			StatusCode:   rw.ResponseWriter.Status(),
			ExpiresAt:    time.Now().UTC().Add(24 * time.Hour),
		})
	}
}
