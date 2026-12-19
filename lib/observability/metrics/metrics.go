package metrics

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/felixge/httpsnoop"
	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

const namespaceAura = "aura"

type Registry struct {
	registry           *prometheus.Registry
	httpRequests       *prometheus.CounterVec
	httpDuration       *prometheus.HistogramVec
	grpcRequests       *prometheus.CounterVec
	grpcDuration       *prometheus.HistogramVec
	grpcClientRequests *prometheus.CounterVec
	grpcClientDuration *prometheus.HistogramVec
	httpClientRequests *prometheus.CounterVec
	httpClientDuration *prometheus.HistogramVec
	eventOperations    *prometheus.CounterVec
	eventDuration      *prometheus.HistogramVec
	relayBatches       *prometheus.CounterVec
	relayPublished     prometheus.Counter
	scenarioOperations *prometheus.CounterVec
	scenarioDuration   *prometheus.HistogramVec
	outboxOnce         sync.Once
}

func New() *Registry {
	counter := func(subsystem, name, help string, labels ...string) *prometheus.CounterVec {
		return prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespaceAura,
				Subsystem: subsystem,
				Name:      name,
				Help:      help,
			}, labels)
	}
	histogram := func(subsystem, name, help string, labels ...string) *prometheus.HistogramVec {
		return prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespaceAura,
				Subsystem: subsystem,
				Name:      name,
				Help:      help,
				Buckets:   []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2, 2.5, 5, 10},
			}, labels)
	}
	r := &Registry{registry: prometheus.NewRegistry()}
	r.httpRequests = counter("http", "requests_total", "Completed HTTP requests.", "method", "route", "status", "surface")
	r.httpDuration = histogram("http", "request_duration_seconds", "HTTP request duration in seconds.", "method", "route", "surface", "status_class")
	r.grpcRequests = counter("grpc", "requests_total", "Completed gRPC requests.", "method", "code")
	r.grpcDuration = histogram("grpc", "request_duration_seconds", "gRPC request duration in seconds.", "method")
	r.grpcClientRequests = counter("grpc_client", "requests_total", "Completed outbound gRPC requests.", "target", "method", "code")
	r.grpcClientDuration = histogram("grpc_client", "request_duration_seconds", "Outbound gRPC request duration.", "target", "method")
	r.httpClientRequests = counter("http_client", "requests_total", "Completed outbound HTTP requests.", "target", "method", "status")
	r.httpClientDuration = histogram("http_client", "request_duration_seconds", "Outbound HTTP request duration.", "target", "method")
	r.eventOperations = counter("event", "operations_total", "Event dispatch and handling attempts.", "operation", "outcome")
	r.eventDuration = histogram("event", "operation_duration_seconds", "Event dispatch and handling duration in seconds.", "operation")
	r.relayBatches = counter("outbox", "batches_total", "Outbox relay batches.", "outcome")
	r.relayPublished = prometheus.NewCounter(prometheus.CounterOpts{Namespace: namespaceAura, Subsystem: "outbox", Name: "published_total", Help: "Events published by the outbox relay."})
	r.scenarioOperations = counter("scenario", "operations_total", "Completed user scenarios by outcome.", "scenario", "outcome")
	r.scenarioDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{Namespace: namespaceAura, Subsystem: "scenario", Name: "duration_seconds", Help: "User scenario duration in seconds.", Buckets: []float64{.01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10}}, []string{"scenario", "outcome"})

	r.registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		r.httpRequests,
		r.httpDuration,
		r.grpcRequests,
		r.grpcDuration,
		r.grpcClientRequests,
		r.grpcClientDuration,
		r.httpClientRequests,
		r.httpClientDuration,
		r.eventOperations,
		r.eventDuration,
		r.relayBatches,
		r.relayPublished,
		r.scenarioOperations,
		r.scenarioDuration,
	)
	return r
}

var Default = New()

func (m *Registry) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

func Handler() http.Handler {
	return Default.Handler()
}

type routeKey struct{}
type routeHolder struct{ pattern string }

func SetHTTPRoute(ctx context.Context, pattern string) {
	if holder, ok := ctx.Value(routeKey{}).(*routeHolder); ok {
		holder.pattern = pattern
	}
}

func HTTPRoute(ctx context.Context) string {
	if holder, ok := ctx.Value(routeKey{}).(*routeHolder); ok {
		return holder.pattern
	}
	return ""
}

func (m *Registry) HTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" || r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}
		surface := "other"
		if strings.HasPrefix(r.URL.Path, "/api/") {
			surface = "api"
		}
		holder := &routeHolder{}
		r = r.WithContext(context.WithValue(r.Context(), routeKey{}, holder))
		observed := httpsnoop.CaptureMetrics(next, w, r)
		route := "unmatched"
		if holder.pattern != "" {
			route = holder.pattern
		}
		if chiCtx := chi.RouteContext(r.Context()); chiCtx != nil && chiCtx.RoutePattern() != "" {
			route = chiCtx.RoutePattern()
		}
		statusClass := "success"
		if observed.Code >= http.StatusInternalServerError {
			statusClass = "error"
		}
		m.httpRequests.WithLabelValues(r.Method, route, strconv.Itoa(observed.Code), surface).Inc()
		m.httpDuration.WithLabelValues(r.Method, route, surface, statusClass).Observe(observed.Duration.Seconds())
	})
}

func HTTP(next http.Handler) http.Handler {
	return Default.HTTP(next)
}

func (m *Registry) UnaryServerInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	start := time.Now()
	response, err := handler(ctx, req)
	m.grpcRequests.WithLabelValues(info.FullMethod, status.Code(err).String()).Inc()
	m.grpcDuration.WithLabelValues(info.FullMethod).Observe(time.Since(start).Seconds())
	return response, err
}

func UnaryServerInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	return Default.UnaryServerInterceptor(ctx, req, info, handler)
}

func (m *Registry) StreamServerInterceptor(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	start := time.Now()
	err := handler(srv, stream)
	m.grpcRequests.WithLabelValues(info.FullMethod, status.Code(err).String()).Inc()
	m.grpcDuration.WithLabelValues(info.FullMethod).Observe(time.Since(start).Seconds())
	return err
}

func StreamServerInterceptor(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	return Default.StreamServerInterceptor(srv, stream, info, handler)
}

func (m *Registry) RecordGRPCClient(target, method, code string, elapsed time.Duration) {
	m.grpcClientRequests.WithLabelValues(target, method, code).Inc()
	m.grpcClientDuration.WithLabelValues(target, method).Observe(elapsed.Seconds())
}

func RecordGRPCClient(target, method, code string, elapsed time.Duration) {
	Default.RecordGRPCClient(target, method, code, elapsed)
}

func (m *Registry) RecordHTTPClient(target, method string, statusCode int, elapsed time.Duration) {
	m.httpClientRequests.WithLabelValues(target, method, strconv.Itoa(statusCode)).Inc()
	m.httpClientDuration.WithLabelValues(target, method).Observe(elapsed.Seconds())
}

func RecordHTTPClient(target, method string, statusCode int, elapsed time.Duration) {
	Default.RecordHTTPClient(target, method, statusCode, elapsed)
}
