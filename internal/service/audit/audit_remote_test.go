package audit

import (
	"encoding/json"
	"go-metrics/internal/handler"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"resty.dev/v3"
)

func TestNewAuditRemoteMetricUpdateListener(t *testing.T) {
	client := resty.New()
	defer client.Close()

	listener := NewAuditRemoteMetricUpdateListener(client)
	assert.Equal(t, handler.MetricsUpdateEventName, listener.EventName())
}

func TestAuditRemoteMetricUpdateListenerHandle(t *testing.T) {
	event := &handler.MetricsUpdateEvent{
		Metrics:   []string{"FreeMemory"},
		IPAddress: "127.0.0.1",
		Timestamp: time.Now().Unix(),
	}

	t.Run("success", func(t *testing.T) {
		called := false

		remoteSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true

			assert.Equal(t, "POST", r.Method)
			assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

			body, _ := io.ReadAll(r.Body)
			reqEvent := &handler.MetricsUpdateEvent{}

			err := json.Unmarshal(body, reqEvent)
			require.NoError(t, err)

			assert.Equal(t, []string{"FreeMemory"}, reqEvent.Metrics)
			assert.Equal(t, "127.0.0.1", reqEvent.IPAddress)

			w.WriteHeader(http.StatusOK)
		}))

		client := resty.New().SetBaseURL(remoteSrv.URL)
		defer client.Close()

		listener := NewAuditRemoteMetricUpdateListener(client)
		err := listener.HandleEvent(t.Context(), event)
		require.NoError(t, err)
		require.True(t, called)
	})
}
