package grpc

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	grpcgo "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

func TestUnaryClientAndServerPropagateTrace(t *testing.T) {
	provider := sdktrace.NewTracerProvider()
	previous, previousPropagation := otel.GetTracerProvider(), otel.GetTextMapPropagator()
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() {
		otel.SetTracerProvider(previous)
		otel.SetTextMapPropagator(previousPropagation)
		_ = provider.Shutdown(context.Background())
	})
	conn, err := grpcgo.NewClient("passthrough:///service", grpcgo.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx, parent := provider.Tracer("test").Start(context.Background(), "parent")
	defer parent.End()
	var child trace.SpanContext
	err = UnaryClient(ctx, "/test.Service/Method", nil, nil, conn, func(ctx context.Context, _ string, _, _ any, _ *grpcgo.ClientConn, _ ...grpcgo.CallOption) error {
		md, ok := metadata.FromOutgoingContext(ctx)
		if !ok || len(md.Get("traceparent")) == 0 {
			t.Fatal("missing traceparent")
		}
		_, err := UnaryServer(metadata.NewIncomingContext(context.Background(), md), nil, &grpcgo.UnaryServerInfo{FullMethod: "/test.Service/Method"}, func(ctx context.Context, _ any) (any, error) {
			child = trace.SpanFromContext(ctx).SpanContext()
			return nil, nil
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if child.TraceID() != parent.SpanContext().TraceID() || child.SpanID() == parent.SpanContext().SpanID() {
		t.Fatal("server span did not continue client trace")
	}
}
