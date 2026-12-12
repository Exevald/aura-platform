package tracing

import (
	"context"
	"net"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	collect "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

type traceReceiver struct {
	collect.UnimplementedTraceServiceServer
	requests chan *collect.ExportTraceServiceRequest
}

func (r *traceReceiver) Export(_ context.Context, req *collect.ExportTraceServiceRequest) (*collect.ExportTraceServiceResponse, error) {
	r.requests <- req
	return &collect.ExportTraceServiceResponse{}, nil
}

func TestOTLPExporter(t *testing.T) {
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
	receiver := &traceReceiver{requests: make(chan *collect.ExportTraceServiceRequest, 1)}
	collect.RegisterTraceServiceServer(server, receiver)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	res := resource.NewWithAttributes("", attribute.String("service.name", "test-service"))
	provider := sdktrace.NewTracerProvider(sdktrace.WithResource(res), sdktrace.WithSyncer(newExporter(conn)))
	ctx, span := provider.Tracer("test").Start(context.Background(), "operation")
	_ = ctx
	span.End()
	if err2 := provider.Shutdown(context.Background()); err2 != nil {
		t.Fatal(err2)
	}
	select {
	case request := <-receiver.requests:
		if len(request.ResourceSpans) != 1 || len(request.ResourceSpans[0].ScopeSpans[0].Spans) != 1 || request.ResourceSpans[0].ScopeSpans[0].Spans[0].Name != "operation" {
			t.Fatalf("invalid exported trace: %v", request)
		}
	default:
		t.Fatal("trace was not exported")
	}
}
