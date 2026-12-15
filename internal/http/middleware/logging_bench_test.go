package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
)

var noopHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
})

func BenchmarkLoggingMiddleware_Parallel(b *testing.B) {
	logger := zerolog.New(io.Discard).Level(zerolog.InfoLevel)
	mw := LoggingMiddleware(&logger)
	handler := mw(noopHandler)

	b.ReportAllocs()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		payload := bytes.Repeat([]byte(`{"id":"PollCount","type":"counter","delta":1}`), 20)

		req := httptest.NewRequest(http.MethodGet, "/log", bytes.NewReader(payload))
		for pb.Next() {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
		}
	})
}
