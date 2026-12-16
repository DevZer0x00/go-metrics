// Package helper содержит вспомогательные утилиты общего назначения,
// включая механизм повторного выполнения операций при временных ошибках.
package helper

import (
	"context"
	"time"

	"github.com/rs/zerolog"
)

// Sleeper абстрагирует ожидание заданного интервала времени,
// позволяя подменять реальные таймеры в юнит-тестах.
type Sleeper interface {
	// Sleep возвращает канал, в который будет отправлено текущее время
	// по истечении интервала duration.
	Sleep(time.Duration) <-chan time.Time
}

// StandardSleeper реализует интерфейс [Sleeper] с использованием стандартного [time.After].
type StandardSleeper struct{}

// Sleep возвращает канал из [time.After], срабатывающий через заданный интервал duration.
func (s *StandardSleeper) Sleep(duration time.Duration) <-chan time.Time {
	return time.After(duration)
}

// RetryableHelper выполняет переданную функцию с повторными попытками
// при возникновении допустимых (повторяемых) ошибок.
type RetryableHelper struct {
	sleeper             Sleeper
	triesPeriods        []time.Duration
	applicableErrorFunc func(error) bool
	logger              *zerolog.Logger
}

// NewRetryableHelper создаёт новый экземпляр [RetryableHelper].
func NewRetryableHelper(
	sleeper Sleeper,
	applicableError func(err error) bool,
	triesPeriods []time.Duration,
	logger *zerolog.Logger,
) *RetryableHelper {
	if triesPeriods == nil {
		triesPeriods = []time.Duration{
			time.Second,
			time.Second * 3,
			time.Second * 5,
		}
	}

	return &RetryableHelper{
		sleeper:             sleeper,
		triesPeriods:        triesPeriods,
		applicableErrorFunc: applicableError,
		logger:              logger,
	}
}

// Run выполняет функцию retryableFunc, повторяя вызов при ошибках, для которых
// applicableErrorFunc возвращает true.
//
// Первая попытка выполняется без задержки, последующие — после ожидания интервалов
// из triesPeriods. Выполнение прерывается при отмене контекста ctx, при получении
// неповторяемой ошибки или после исчерпания всех попыток (возвращается последняя ошибка).
func (helper *RetryableHelper) Run(ctx context.Context, retryableFunc func() error) error {
	tries := append([]time.Duration{0}, helper.triesPeriods...)
	try := 0

	var err error

	for _, sleepDur := range tries {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-helper.sleeper.Sleep(sleepDur):
		}

		if try > 0 {
			helper.logger.Info().Err(err).Int("try", try).Msg("retry")
		}
		err = retryableFunc()
		if err == nil {
			return nil
		}

		if helper.applicableErrorFunc(err) {
			try++
		} else {
			return err
		}
	}

	return err
}
