package audit

import (
	"context"
	"fmt"
	"go-metrics/internal/event"
	"go-metrics/internal/handler"

	"resty.dev/v3"
)

type RemoteMetricUpdateListener struct {
	client *resty.Client
}

func NewAuditRemoteMetricUpdateListener(client *resty.Client) *RemoteMetricUpdateListener {
	return &RemoteMetricUpdateListener{client: client}
}

func (l *RemoteMetricUpdateListener) EventName() event.EventName {
	return handler.MetricsUpdateEventName
}

func (l *RemoteMetricUpdateListener) HandleEvent(ctx context.Context, event event.Event) error {
	resp, err := l.client.R().
		SetHeader("Content-Type", "application/json").
		WithContext(ctx).
		SetBody(event).
		Post("")

	if err != nil {
		return err
	}

	if resp.IsStatusFailure() {
		return fmt.Errorf("remote metric update event failed: %s. Content: %s", resp.Status(), resp.String())
	}

	return nil
}
