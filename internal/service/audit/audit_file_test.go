package audit

import (
	"encoding/json"
	"go-metrics/internal/handler"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileHandleEvent(t *testing.T) {
	file, err := os.CreateTemp("", "file*")
	require.NoError(t, err)

	defer func(filename string) {
		_ = os.Remove(filename)
	}(file.Name())

	listener, err := NewAuditFileMetricUpdateListener(file.Name())
	require.NoError(t, err)

	event := handler.MetricsUpdateEvent{
		Metrics:   []string{"metric1"},
		IPAddress: "127.0.0.1",
		Timestamp: time.Now().Unix(),
	}

	err = listener.HandleEvent(t.Context(), &event)
	require.NoError(t, err)

	buffer, err := os.ReadFile(file.Name())
	require.NoError(t, err)
	assert.NotEmpty(t, buffer)

	metric := &handler.MetricsUpdateEvent{}
	err = json.Unmarshal(buffer, &metric)
	require.NoError(t, err)
}
