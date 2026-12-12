package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestServerAndClientShareTrace(t *testing.T) {
	provider := sdktrace.NewTracerProvider()
	previous, previousPropagation := otel.GetTracerProvider(), otel.GetTextMapPropagator()
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() {
		otel.SetTracerProvider(previous)
		otel.SetTextMapPropagator(previousPropagation)
		_ = provider.Shutdown(context.Background())
	})

	var serverTrace, outboundTrace trace.TraceID
	client := Client(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		ctx := otel.GetTextMapPropagator().Extract(context.Background(), propagation.HeaderCarrier(req.Header))
		outboundTrace = trace.SpanContextFromContext(ctx).TraceID()
		return &http.Response{StatusCode: 204, Header: make(http.Header), Body: http.NoBody}, nil
	}), "upstream")

	handler := Server(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serverTrace = trace.SpanFromContext(r.Context()).SpanContext().TraceID()
		outbound, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, "http://upstream/", http.NoBody)
		response, err := client.RoundTrip(outbound)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		w.WriteHeader(204)
	}))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", http.NoBody))
	if !serverTrace.IsValid() || serverTrace != outboundTrace {
		t.Fatal("HTTP client did not propagate server trace")
	}
}
