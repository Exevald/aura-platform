package messaging

import (
	"context"
	"testing"

	"github.com/distributed-programming-2026/go-sdk/pkg/amqp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

type captureProducer struct {
	amqp.Producer
	delivery amqp.Delivery
}

func (p *captureProducer) Publish(_ context.Context, delivery amqp.Delivery) error {
	p.delivery = delivery
	return nil
}

func TestPublishAndConsumeShareTrace(t *testing.T) {
	provider := sdktrace.NewTracerProvider()
	previous := otel.GetTracerProvider()
	previousPropagation := otel.GetTextMapPropagator()
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() {
		otel.SetTracerProvider(previous)
		otel.SetTextMapPropagator(previousPropagation)
		_ = provider.Shutdown(context.Background())
	})
	ctx, publish := provider.Tracer("test").Start(context.Background(), "publish")
	producer := &captureProducer{}
	if err := Producer(producer).Publish(ctx, amqp.Delivery{Type: "Sample"}); err != nil {
		t.Fatal(err)
	}
	got := trace.SpanContext{}
	handler := Handler(func(ctx context.Context, _ amqp.Delivery) amqp.Disposition {
		got = trace.SpanFromContext(ctx).SpanContext()
		return amqp.Ack
	})
	if handler(context.Background(), producer.delivery) != amqp.Ack {
		t.Fatal("message not acknowledged")
	}
	if got.TraceID() != publish.SpanContext().TraceID() || got.SpanID() == publish.SpanContext().SpanID() {
		t.Fatal("consumer did not continue publish trace")
	}
	publish.End()
}
