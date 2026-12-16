package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"sync"

	"github.com/rs/zerolog"
)

var gzipReaderPool = sync.Pool{
	New: func() any {
		return &gzip.Reader{}
	},
}

type poolGzipReadCloser struct {
	gz   *gzip.Reader
	body io.ReadCloser
}

func (rc *poolGzipReadCloser) Read(p []byte) (n int, err error) {
	return rc.gz.Read(p)
}

func (rc *poolGzipReadCloser) Close() error {
	errGz := rc.gz.Close()
	errB := rc.body.Close()

	gzipReaderPool.Put(rc.gz)
	rc.gz = nil
	rc.body = nil

	if errGz != nil {
		return errGz
	}

	return errB
}

// GzipEncodedMiddleware возвращает HTTP middleware, которое прозрачно распаковывает
// тело входящего запроса, если заголовок `Content-Encoding` имеет значение `gzip`.
func GzipEncodedMiddleware(logger *zerolog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Content-Encoding") == "gzip" {
				gz := gzipReaderPool.Get().(*gzip.Reader)
				err := gz.Reset(r.Body)
				if err != nil {
					gzipReaderPool.Put(gz)

					logger.
						Error().
						Err(err).
						Msg("error creating gzip reader")
					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
					return
				}

				r.Body = &poolGzipReadCloser{
					gz:   gz,
					body: r.Body,
				}

				r.Header.Del("Content-Encoding")
				r.ContentLength = -1
			}

			next.ServeHTTP(w, r)
		})
	}
}
