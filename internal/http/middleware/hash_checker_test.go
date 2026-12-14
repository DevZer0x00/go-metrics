package middleware

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func calcHMAC(key, data string) string {
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func TestHashCheckerMiddleware(t *testing.T) {
	const secretKey = "super-secret-key"
	const reqBody = `{"id":"Alloc","type":"gauge","value":123.4}`
	const respBody = `{"status":"ok"}`

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		assert.Equal(t, reqBody, string(body))

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(respBody))
	})

	t.Run("success", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/update", bytes.NewBufferString(reqBody))
		req.Header.Set("HashSHA256", calcHMAC(secretKey, reqBody))
		rec := httptest.NewRecorder()

		handler := HashCheckerMiddleware(secretKey)(nextHandler)
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, respBody, rec.Body.String())
		assert.Equal(t, calcHMAC(secretKey, respBody), rec.Header().Get("HashSHA256"))
	})

	t.Run("empty hashKey", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/update", bytes.NewBufferString(reqBody))
		req.Header.Set("HashSHA256", "any-hash")
		rec := httptest.NewRecorder()

		handler := HashCheckerMiddleware("")(nextHandler)
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, respBody, rec.Body.String())
		assert.Empty(t, rec.Header().Get("HashSHA256"))
	})

	t.Run("missing HashSHA256 header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/update", bytes.NewBufferString(reqBody))
		rec := httptest.NewRecorder()

		handler := HashCheckerMiddleware(secretKey)(nextHandler)
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, respBody, rec.Body.String())
		assert.Empty(t, rec.Header().Get("HashSHA256"))
	})

	t.Run("invalid hash", func(t *testing.T) {
		nextCalled := false
		handler := HashCheckerMiddleware(secretKey)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		}))

		req := httptest.NewRequest(http.MethodPost, "/update", bytes.NewBufferString(reqBody))
		req.Header.Set("HashSHA256", calcHMAC("wrong-key", reqBody))
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.False(t, nextCalled)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
