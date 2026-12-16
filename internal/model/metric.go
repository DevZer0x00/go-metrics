package model

import (
	"crypto/md5"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	// Counter обозначает накопительный целочисленный счётчик.
	Counter = "counter"
	// Gauge обозначает метрику с плавающей точкой, хранящую текущее мгновенное значение.
	Gauge = "gauge"
)

// Metric представляет единичную метрику с идентификатором, типом и значением.
type Metric struct {
	// ID задаёт уникальное имя метрики.
	ID string `json:"id"`
	// MType определяет тип метрики ([Counter] или [Gauge]).
	MType string `json:"type"`
	// Delta хранит приращение или накопленное значение для метрик типа [Counter].
	Delta *int64 `json:"delta,omitempty"`
	// Value хранит текущее значение для метрик типа [Gauge].
	Value *float64 `json:"value,omitempty"`
	hash  string
}

var calculatedHashes = map[string]string{}
var mx sync.RWMutex

// NewMetric создаёт новый экземпляр [Metric] с идентификатором id и типом mtype,
// инициализируя нулевым значением поле Delta (для [Counter]) или Value (для [Gauge]).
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

// UpdateDelta прибавляет value к текущему значению Delta и возвращает обновлённый итог.
// Вызывать метод следует только для метрик типа [Counter] с инициализированным полем Delta.
func (metric *Metric) UpdateDelta(value int64) int64 {
	*metric.Delta += value

	return *metric.Delta
}

// UpdateValue перезаписывает текущее значение Value переданным value и возвращает его.
// Вызывать метод следует только для метрик типа [Gauge] с инициализированным полем Value.
func (metric *Metric) UpdateValue(value float64) float64 {
	*metric.Value = value

	return *metric.Value
}

// ValueToString возвращает строковое представление текущего значения метрики:
// десятичное целое число для [Counter] или число с фиксированной точностью до 3 знаков
// после запятой с удалением завершающего нуля для [Gauge].
// Для неизвестного типа метрики возвращает пустую строку.
func (metric *Metric) ValueToString() string {
	switch metric.MType {
	case Counter:
		return strconv.FormatInt(*metric.Delta, 10)
	case Gauge:
		return strings.TrimSuffix(strconv.FormatFloat(*metric.Value, 'f', 3, 64), "0")
	}

	return ""
}

// Hash возвращает MD5-хеш идентификатора метрики в шестнадцатеричном формате,
func (metric *Metric) Hash() string {
	if len(metric.hash) == 0 {
		metric.hash = GetMetricHash(metric.ID)
	}

	return metric.hash
}

// Clone создаёт глубокую копию метрики, выделяя новую память для указателей Delta или Value.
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

// GetMetricHash возвращает MD5-хеш строки id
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
