package middleware

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
)

func compressData(b *testing.B, data []byte) []byte {
	b.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	if _, err := gw.Write(data); err != nil {
		b.Fatal(err)
	}
	if err := gw.Close(); err != nil {
		b.Fatal(err)
	}
	return buf.Bytes()
}

var nextHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body)
	_ = r.Body.Close()
	w.WriteHeader(http.StatusOK)
})

func BenchmarkGzipEncodedMiddleware_Batch(b *testing.B) {
	logger := zerolog.Nop()
	mw := GzipEncodedMiddleware(&logger)
	handler := mw(nextHandler)

	rawBatch := bytes.Repeat([]byte(`{"id":"MetricName","type":"gauge","value":99.95},`), 50)
	compressed := compressData(b, rawBatch)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/updates/", bytes.NewReader(compressed))
		req.Header.Set("Content-Encoding", "gzip")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}

func BenchmarkGzipEncodedMiddleware_Parallel(b *testing.B) {
	logger := zerolog.Nop()
	mw := GzipEncodedMiddleware(&logger)
	handler := mw(nextHandler)

	rawBatch := bytes.Repeat([]byte(`{"id":"MetricName","type":"gauge","value":99.95},`), 50)
	compressed := compressData(b, rawBatch)

	b.ReportAllocs()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			req := httptest.NewRequest(http.MethodPost, "/updates/", bytes.NewReader(compressed))
			req.Header.Set("Content-Encoding", "gzip")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
		}
	})
}
