package http

import (
	"net/http"
	"time"

	"github.com/distributed-programming-2026/lib/observability/metrics"
	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func Server(next http.Handler) http.Handler {
	return metrics.HTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" || r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}
		ctx := otel.GetTextMapPropagator().Extract(r.Context(), propagation.HeaderCarrier(r.Header))
		ctx, span := otel.Tracer("aura/http").Start(ctx, r.Method, trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()
		next.ServeHTTP(w, r.WithContext(ctx))
		pattern := metrics.HTTPRoute(ctx)
		if route := chi.RouteContext(ctx); route != nil && route.RoutePattern() != "" {
			pattern = route.RoutePattern()
		}
		if pattern != "" {
			span.SetName(r.Method + " " + pattern)
			span.SetAttributes(attribute.String("http.route", pattern))
		}
	}))
}

type transport struct {
	base   http.RoundTripper
	target string
}

func Client(base http.RoundTripper, target string) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return transport{base: base, target: target}
}

func (t transport) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	ctx, span := otel.Tracer("aura/http").Start(req.Context(), req.Method+" "+t.target, trace.WithSpanKind(trace.SpanKindClient))
	defer span.End()
	outbound := req.WithContext(ctx)
	outbound.Header = req.Header.Clone()
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(outbound.Header))
	response, err := t.base.RoundTrip(outbound)
	if err != nil {
		span.RecordError(err)
		metrics.RecordHTTPClient(t.target, req.Method, 0, time.Since(start))
		return nil, err
	}
	metrics.RecordHTTPClient(t.target, req.Method, response.StatusCode, time.Since(start))
	span.SetAttributes(attribute.Int("http.response.status_code", response.StatusCode), attribute.String("server.address", t.target))
	return response, nil
}
