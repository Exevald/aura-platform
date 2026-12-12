package event

import (
	"context"
	"fmt"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"
)

type Dispatcher interface {
	Dispatch(message proto.Message) error
}

type dispatcherProxy struct {
	ctx      context.Context
	producer string
	d        event.Dispatcher
}

func NewDispatcherProxy(ctx context.Context, producer string, d event.Dispatcher) Dispatcher {
	return &dispatcherProxy{
		ctx:      ctx,
		producer: producer,
		d:        d,
	}
}

func (d dispatcherProxy) Dispatch(message proto.Message) error {
	ctx, span := otel.Tracer("aura/messaging").Start(
		d.ctx,
		"event.enqueue",
		trace.WithSpanKind(trace.SpanKindProducer),
	)
	defer span.End()
	envelope, err := event.New(ctx, d.producer, string(message.ProtoReflect().Type().Descriptor().Name()), message)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("create envelope: %w", err)
	}
	err = d.d.Dispatch(ctx, envelope)
	if err != nil {
		span.RecordError(err)
	}
	return err
}
