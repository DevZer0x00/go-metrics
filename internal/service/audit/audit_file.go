package audit

import (
	"context"
	"encoding/json"
	"go-metrics/internal/event"
	"go-metrics/internal/handler"
	"os"
	"sync"
)

type FileMetricUpdateListener struct {
	file *os.File
	mu   sync.Mutex
}

func NewAuditFileMetricUpdateListener(filePath string) (*FileMetricUpdateListener, error) {
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	return &FileMetricUpdateListener{file: file}, nil
}

func (l *FileMetricUpdateListener) EventName() event.EventName {
	return handler.MetricsUpdateEventName
}

func (l *FileMetricUpdateListener) HandleEvent(ctx context.Context, event event.Event) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	err := json.NewEncoder(l.file).Encode(event)
	if err != nil {
		return err
	}

	return nil
}
