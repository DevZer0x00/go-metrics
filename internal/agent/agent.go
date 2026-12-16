// Package agent реализует клиентского агента для сбора runtime-метрик
// и их отправки на сервер сбора метрик по HTTP.
package agent

import (
	"context"
	"errors"
	"fmt"
	"go-metrics/internal/config"
	"go-metrics/internal/model"
	"go-metrics/internal/resty/middleware"
	"net"
	"time"

	"github.com/rs/zerolog"
	"resty.dev/v3"
)

// MetricsAgent собирает runtime метрики и отправляет их пакетами на сервер.
type MetricsAgent struct {
	httpClient *resty.Client
	serverAddr *config.ServerAddr
	collector  *collector
	logger     *zerolog.Logger
}

// NewMetricsAgent создаёт и настраивает новый экземпляр [MetricsAgent].
func NewMetricsAgent(client *resty.Client, addr *config.ServerAddr, hashKey string, logger *zerolog.Logger) *MetricsAgent {
	client.AddContentTypeEncoder("application/json", resty.InMemoryJSONMarshal)
	client.AddRequestMiddleware(middleware.RequestGzipCompress(logger))
	client.AddRequestMiddleware(middleware.RequestHeaderHasher(hashKey))

	client.SetRetryAllowNonIdempotent(true)
	client.SetRetryCount(3)
	client.AddRetryConditions(func(_ *resty.Response, err error) bool {
		var netErr net.Error

		return errors.As(err, &netErr)
	})

	tries := []time.Duration{
		time.Second,
		time.Second * 3,
		time.Second * 5,
	}
	client.SetRetryDelayStrategy(func(r *resty.Response, err error) (time.Duration, error) {
		return tries[r.Request.Attempt-1], err
	})

	return &MetricsAgent{
		httpClient: client,
		serverAddr: addr,
		collector:  newCollector(),
		logger:     logger,
	}
}

// CollectMemMetrics собирает метрики.
func (a *MetricsAgent) CollectMemMetrics(ctx context.Context) error {
	err := a.collector.CollectMemMetrics(ctx)
	if err != nil {
		return err
	}

	return nil
}

// CollectGopsutilMetrics собирает системные метрики (загрузка CPU, использование памяти)
// с помощью gopsutil.
func (a *MetricsAgent) CollectGopsutilMetrics(ctx context.Context) error {
	err := a.collector.CollectGopsutilMetrics(ctx)
	if err != nil {
		return err
	}

	return nil
}

// Snapshot возвращает текущий снимок всех накопленных метрик в виде среза [model.Metric].
func (a *MetricsAgent) Snapshot(ctx context.Context) []*model.Metric {
	return a.collector.GetSnapshot(ctx)
}

// SendReports отправляет переданный срез метрик на эндпоинт `/updates/` сервера методом POST.
// В случае ошибки выполнения HTTP-запроса возвращает обёрнутую ошибку.
func (a *MetricsAgent) SendReports(ctx context.Context, metrics []*model.Metric) error {
	_, err := a.httpClient.R().
		SetContext(ctx).
		SetBody(metrics).
		Post(fmt.Sprintf("http://%s/updates/", a.serverAddr.Addr))
	if err != nil {
		return fmt.Errorf("error making request: %w", err)
	}

	return nil
}
