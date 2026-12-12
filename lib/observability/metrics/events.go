package metrics

import (
	"context"
	"time"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
)

func (m *Registry) EventDispatcher() event.DispatcherMiddleware {
	return func(next event.Dispatcher) event.Dispatcher {
		return event.DispatcherFunc(func(ctx context.Context, envelope event.Envelope) error {
			start := time.Now()
			err := next.Dispatch(ctx, envelope)
			m.observeEvent("dispatch", err, time.Since(start))
			return err
		})
	}
}

func EventDispatcher() event.DispatcherMiddleware {
	return Default.EventDispatcher()
}

func (m *Registry) EventHandler() event.HandlerMiddleware {
	return func(next event.Handler) event.Handler {
		return event.HandlerFunc(func(ctx context.Context, envelope event.Envelope) error {
			start := time.Now()
			err := next.Handle(ctx, envelope)
			m.observeEvent("handle", err, time.Since(start))
			return err
		})
	}
}

func EventHandler() event.HandlerMiddleware {
	return Default.EventHandler()
}

func (m *Registry) observeEvent(operation string, err error, duration time.Duration) {
	outcome := "success"
	if err != nil {
		outcome = "error"
	}
	m.eventOperations.WithLabelValues(operation, outcome).Inc()
	m.eventDuration.WithLabelValues(operation).Observe(duration.Seconds())
}

func (m *Registry) RecordRelayBatch(processed int, err error) {
	outcome := "success"
	if err != nil {
		outcome = "error"
	}
	m.relayBatches.WithLabelValues(outcome).Inc()
	if processed > 0 {
		m.relayPublished.Add(float64(processed))
	}
}

func RecordRelayBatch(processed int, err error) {
	Default.RecordRelayBatch(processed, err)
}
