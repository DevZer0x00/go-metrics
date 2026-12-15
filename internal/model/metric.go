package model

import (
	"crypto/md5"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	Counter = "counter"
	Gauge   = "gauge"
)

type Metric struct {
	ID    string   `json:"id"`
	MType string   `json:"type"`
	Delta *int64   `json:"delta,omitempty"`
	Value *float64 `json:"value,omitempty"`
	hash  string
}

var calculatedHashes = map[string]string{}
var mx sync.RWMutex

func (metric *Metric) UpdateDelta(value int64) int64 {
	*metric.Delta += value

	return *metric.Delta
}

func (metric *Metric) UpdateValue(value float64) float64 {
	*metric.Value = value

	return *metric.Value
}

func (metric *Metric) ValueToString() string {
	switch metric.MType {
	case Counter:
		return strconv.FormatInt(*metric.Delta, 10)
	case Gauge:
		return strings.TrimSuffix(strconv.FormatFloat(*metric.Value, 'f', 3, 64), "0")
	}

	return ""
}

func (metric *Metric) Hash() string {
	if len(metric.hash) == 0 {
		metric.hash = GetMetricHash(metric.ID)
	}

	return metric.hash
}

func (metric *Metric) Clone() *Metric {
	metricCopy := NewMetric(metric.ID, metric.MType)
	switch metric.MType {
	case Counter:
		delta := *metric.Delta
		metricCopy.Delta = &delta
	case Gauge:
		value := *metric.Value
		metricCopy.Value = &value
	}

	return metricCopy
}

func NewMetric(id string, mtype string) *Metric {
	metric := &Metric{
		ID:    id,
		MType: mtype,
	}
	metric.hash = GetMetricHash(metric.ID)

	switch mtype {
	case Counter:
		metric.Delta = new(int64)
	case Gauge:
		metric.Value = new(float64)
	}

	return metric
}

func GetMetricHash(id string) string {
	mx.RLock()
	if metric, ok := calculatedHashes[id]; ok {
		mx.RUnlock()
		return metric
	}
	mx.RUnlock()

	metric := fmt.Sprintf("%x", md5.Sum([]byte(id)))
	mx.Lock()
	calculatedHashes[id] = metric
	mx.Unlock()

	return metric
}
