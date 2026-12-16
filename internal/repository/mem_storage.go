package repository

import (
	"context"
	"go-metrics/internal/model"
	"maps"
	"slices"
	"sync"
)

// MemStorage реализация service.MetricRepository для хранения метрик в памяти.
// Все методы безопасны для конкурентного доступа из нескольких горутин.
type MemStorage struct {
	counter map[string]*model.Metric
	gauge   map[string]*model.Metric
	mx      sync.RWMutex
}

// NewMemStorage возвращает инициализированное хранилище.
func NewMemStorage() *MemStorage {
	return &MemStorage{
		counter: make(map[string]*model.Metric),
		gauge:   make(map[string]*model.Metric),
	}
}

// GetOrRegister возвращает существующую метрику с типом mtype и именем name
// или создаёт и сохраняет новую с нулевым значением.
func (ms *MemStorage) GetOrRegister(ctx context.Context, mtype, name string) (*model.Metric, error) {
	hash := model.GetMetricHash(name)

	ms.mx.RLock()
	metrics, ok := ms.getMetricMapByType(mtype)[hash]
	ms.mx.RUnlock()

	if !ok {
		metrics = model.NewMetric(name, mtype)
		_ = ms.Save(ctx, metrics)
	}

	return metrics, nil
}

// Save сохраняет или перезаписывает метрику metric в хранилище.
func (ms *MemStorage) Save(ctx context.Context, metric *model.Metric) error {
	ms.mx.Lock()
	defer ms.mx.Unlock()

	ms.getMetricMapByType(metric.MType)[metric.Hash()] = metric

	return nil
}

// UpdateAndSaveBatch сохраняет переданный срез метрик metrics
func (ms *MemStorage) UpdateAndSaveBatch(ctx context.Context, metrics []*model.Metric) error {
	ms.mx.Lock()
	defer ms.mx.Unlock()

	for _, metric := range metrics {
		ms.getMetricMapByType(metric.MType)[metric.Hash()] = metric
	}

	return nil
}

// Has проверяет, существует ли в хранилище метрика с типом mtype и именем name.
func (ms *MemStorage) Has(ctx context.Context, mtype, name string) (bool, error) {
	ms.mx.RLock()
	defer ms.mx.RUnlock()

	hash := model.GetMetricHash(name)
	_, ok := ms.getMetricMapByType(mtype)[hash]

	return ok, nil
}

// All возвращает срез всех сохранённых в памяти метрик обоих типов ([model.Counter] и [model.Gauge]).
func (ms *MemStorage) All(ctx context.Context) ([]*model.Metric, error) {
	ms.mx.RLock()
	defer ms.mx.RUnlock()

	res := make([]*model.Metric, 0, len(ms.counter)+len(ms.gauge))

	res = append(res, slices.Collect(maps.Values(ms.counter))...)
	res = append(res, slices.Collect(maps.Values(ms.gauge))...)

	return res, nil
}

func (ms *MemStorage) getMetricMapByType(mtype string) map[string]*model.Metric {
	var metricMap map[string]*model.Metric

	switch mtype {
	case model.Counter:
		metricMap = ms.counter
	case model.Gauge:
		metricMap = ms.gauge
	}

	return metricMap
}
