package event

import (
	"context"
	"io"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testEventName1 = EventName("test1")
var testEventName2 = EventName("test2")

type testEvent1 struct {
	id             string
	additionalData string
}

func (event *testEvent1) Name() EventName {
	return "test1"
}

type testListener1 struct {
	handleFunc func(ctx context.Context, event Event) error
}

func (listener *testListener1) EventName() EventName {
	return testEventName1
}

func (listener *testListener1) HandleEvent(ctx context.Context, event Event) error {
	return listener.handleFunc(ctx, event)
}

type testListener2 struct {
	handleFunc func(ctx context.Context, event Event) error
}

func (listener *testListener2) EventName() EventName {
	return testEventName2
}

func (listener *testListener2) HandleEvent(ctx context.Context, event Event) error {
	return listener.handleFunc(ctx, event)
}

func TestDispatcher(t *testing.T) {
	called := false

	logger := zerolog.New(io.Discard)
	dispatcher := NewDispatcher(&logger)
	err := dispatcher.AddListener(&testListener1{
		handleFunc: func(ctx context.Context, event Event) error {
			called = true

			assert.Implements(t, (*Event)(nil), event)

			if val, ok := event.(*testEvent1); ok {
				assert.Equal(t, "1", val.id)
				assert.Equal(t, "data", val.additionalData)
			}

			return nil
		},
	})
	require.NoError(t, err)
	assert.Len(t, dispatcher.listeners, 1)

	err = dispatcher.AddListener(&testListener2{
		handleFunc: func(ctx context.Context, event Event) error {
			called = true

			assert.Implements(t, (*Event)(nil), event)

			return nil
		},
	})
	require.NoError(t, err)

	err = dispatcher.Dispatch(t.Context(), &testEvent1{
		id:             "1",
		additionalData: "data",
	})
	require.NoError(t, err)
	require.True(t, called)
}
