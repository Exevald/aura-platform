package messaging

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/amqp"
	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	eventamqp "github.com/distributed-programming-2026/go-sdk/pkg/event/amqp"
	rabbit "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func Publisher() event.DispatcherMiddleware {
	return func(next event.Dispatcher) event.Dispatcher {
		return event.DispatcherFunc(func(ctx context.Context, envelope event.Envelope) error {
			ctx, span := otel.Tracer("aura/messaging").Start(ctx, "event.publish", trace.WithSpanKind(trace.SpanKindProducer), trace.WithAttributes(attribute.String("messaging.event_type", envelope.Type())))
			defer span.End()
			err := next.Dispatch(ctx, envelope)
			if err != nil {
				span.RecordError(err)
			}
			return err
		})
	}
}

type producer struct {
	amqp.Producer
}

func Producer(next amqp.Producer) amqp.Producer {
	return producer{Producer: next}
}

func (p producer) Publish(ctx context.Context, delivery amqp.Delivery) error {
	if delivery.Headers == nil {
		delivery.Headers = rabbit.Table{}
	}
	fields := propagation.MapCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, fields)
	for key, value := range fields {
		delivery.Headers[key] = value
	}
	return p.Producer.Publish(ctx, delivery)
}

type headerCarrier rabbit.Table

func (h headerCarrier) Get(key string) string {
	value, _ := rabbit.Table(h)[key].(string)
	return value
}
func (h headerCarrier) Set(key, value string) {
	rabbit.Table(h)[key] = value
}

func (h headerCarrier) Keys() []string {
	keys := make([]string, 0, len(h))
	for key := range h {
		keys = append(keys, key)
	}
	return keys
}

func Handler(next amqp.Handler) amqp.Handler {
	return func(ctx context.Context, delivery amqp.Delivery) amqp.Disposition {
		ctx = otel.GetTextMapPropagator().Extract(ctx, headerCarrier(delivery.Headers))
		ctx, span := otel.Tracer("aura/messaging").Start(ctx, "event.handle", trace.WithSpanKind(trace.SpanKindConsumer), trace.WithAttributes(attribute.String("messaging.event_type", delivery.Type)))
		defer span.End()
		outcome := next(ctx, delivery)
		if outcome != amqp.Ack {
			span.SetAttributes(attribute.String("messaging.outcome", "rejected"))
		}
		return outcome
	}
}

func NewHandler(next event.Handler) (amqp.Handler, error) {
	handler, err := eventamqp.NewHandler(next)
	if err != nil {
		return nil, err
	}
	return Handler(handler), nil
}
