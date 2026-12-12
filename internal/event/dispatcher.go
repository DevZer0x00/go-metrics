package event

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sync"

	"github.com/rs/zerolog"
)

type EventName string

type Event interface {
	Name() EventName
}

type Listener interface {
	EventName() EventName
	HandleEvent(ctx context.Context, event Event) error
}

type Dispatcher struct {
	listeners map[EventName][]Listener
	logger    *zerolog.Logger
	mx        sync.RWMutex
}

func NewDispatcher(logger *zerolog.Logger) *Dispatcher {
	return &Dispatcher{
		listeners: make(map[EventName][]Listener),
		logger:    logger,
	}
}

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
					err = fmt.Errorf("Recovered from panic: %v on event %q\n%s", r, event.Name(), debug.Stack())
				}
			}()

			return listener.HandleEvent(ctx, event)
		}()

		errs = errors.Join(errs, err)
	}

	return errs
}

func (d *Dispatcher) AddListener(listener Listener) error {
	return d.AddListeners(listener)
}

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
