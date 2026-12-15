package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCounterMetrics(t *testing.T) {
	t.Run("counter", func(t *testing.T) {
		m := NewMetric("PollCount", Counter)

		require.NotNil(t, m)
		assert.Equal(t, "PollCount", m.ID)
		assert.Equal(t, Counter, m.MType)
		require.NotNil(t, m.Delta)
		assert.Equal(t, int64(0), *m.Delta)
		assert.Nil(t, m.Value)
		assert.Equal(t, GetMetricHash("PollCount"), m.Hash())
	})

	t.Run("gauge", func(t *testing.T) {
		m := NewMetric("Alloc", Gauge)

		require.NotNil(t, m)
		assert.Equal(t, "Alloc", m.ID)
		assert.Equal(t, Gauge, m.MType)
		require.NotNil(t, m.Value)
		assert.Equal(t, 0.0, *m.Value)
		assert.Nil(t, m.Delta)
		assert.Equal(t, GetMetricHash("Alloc"), m.Hash())
	})

	t.Run("unknown type", func(t *testing.T) {
		m := NewMetric("Unknown", "histogram")

		require.NotNil(t, m)
		assert.Nil(t, m.Delta)
		assert.Nil(t, m.Value)
	})
}

func TestMetric_Clone(t *testing.T) {
	t.Run("clone counter", func(t *testing.T) {
		orig := NewMetric("PollCount", Counter)
		orig.UpdateDelta(10)

		cloned := orig.Clone()
		require.NotNil(t, cloned)
		assert.NotSame(t, orig, cloned)
		assert.NotSame(t, orig.Delta, cloned.Delta)
		assert.Equal(t, int64(10), *cloned.Delta)
		assert.Equal(t, orig.Hash(), cloned.Hash())

		cloned.UpdateDelta(5)
		assert.Equal(t, int64(10), *orig.Delta)
		assert.Equal(t, int64(15), *cloned.Delta)
	})

	t.Run("clone gauge", func(t *testing.T) {
		orig := NewMetric("Alloc", Gauge)
		orig.UpdateValue(99.5)

		cloned := orig.Clone()
		require.NotNil(t, cloned)
		assert.NotSame(t, orig, cloned)
		assert.NotSame(t, orig.Value, cloned.Value)
		assert.Equal(t, 99.5, *cloned.Value)
		assert.Equal(t, orig.Hash(), cloned.Hash())

		cloned.UpdateValue(1.5)
		assert.Equal(t, 99.5, *orig.Value)
		assert.Equal(t, 1.5, *cloned.Value)
	})
}
