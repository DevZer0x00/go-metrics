// Package event реализует синхронный потокобезопасный диспетчер доменных событий
// для подписки слушателей и рассылки уведомлений (например, событий аудита).
package event

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sync"

	"github.com/rs/zerolog"
)

// EventName представляет уникальный строковый идентификатор типа события.
type EventName string

// Event описывает базовый интерфейс события, обрабатываемого диспетчером [Dispatcher].
type Event interface {
	// Name возвращает имя типа события, по которому подбираются слушатели.
	Name() EventName
}

// Listener определяет обработчик конкретного типа событий.
type Listener interface {
	// EventName возвращает имя события, на которое подписан слушатель.
	EventName() EventName
	// HandleEvent выполняет обработку переданного события event в рамках контекста ctx.
	HandleEvent(ctx context.Context, event Event) error
}

// Dispatcher хранит зарегистрированных слушателей и синхронно доставляет им события.
type Dispatcher struct {
	listeners map[EventName][]Listener
	logger    *zerolog.Logger
	mx        sync.RWMutex
}

// NewDispatcher создаёт и инициализирует новый экземпляр [Dispatcher].
func NewDispatcher(logger *zerolog.Logger) *Dispatcher {
	return &Dispatcher{
		listeners: make(map[EventName][]Listener),
		logger:    logger,
	}
}

// Dispatch синхронно передаёт событие event всем слушателям, подписанным на [Event.Name],
// в порядке их регистрации.
//
// Перед запуском каждого обработчика проверяется отмена контекста ctx. Паники внутри
// [Listener.HandleEvent] перехватываются и преобразуются в ошибки со стектрейсом,
// не прерывая выполнение остальных слушателей. Все возникшие ошибки объединяются
// с помощью [errors.Join]. Если передан nil вместо события, возвращается ошибка.
func (d *Dispatcher) Dispatch(ctx context.Context, event Event) error {
	if event == nil {
		return errors.New("nil event")
	}

	d.mx.RLock()
	listeners := d.listeners[event.Name()]
	copiedListeners := make([]Listener, len(listeners))
	copy(copiedListeners, listeners)
	d.mx.RUnlock()

	var errs error

	for _, listener := range copiedListeners {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		err := func() (err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("recovered from panic: %v on event %q\n%s", r, event.Name(), debug.Stack())
				}
			}()

			return listener.HandleEvent(ctx, event)
		}()

		errs = errors.Join(errs, err)
	}

	return errs
}

// AddListener регистрирует одного слушателя listener в диспетчере.
// Является обёрткой над [Dispatcher.AddListeners].
func (d *Dispatcher) AddListener(listener Listener) error {
	return d.AddListeners(listener)
}

// AddListeners регистрирует одного или нескольких слушателей в диспетчере.
// Если хотя бы один из переданных слушателей равен nil, возвращается ошибка.
func (d *Dispatcher) AddListeners(listeners ...Listener) error {
	d.mx.Lock()
	defer d.mx.Unlock()

	for _, listener := range listeners {
		if listener == nil {
			return errors.New("nil listener")
		}

		name := listener.EventName()
		d.listeners[name] = append(d.listeners[name], listener)
	}

	return nil
}
