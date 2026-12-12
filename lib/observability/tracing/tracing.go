package tracing

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Config struct {
	Service     string
	Role        string
	Endpoint    string
	Enabled     bool
	SampleRatio float64
}

func FromEnv(service, role string) (Config, error) {
	c := Config{Service: service, Role: role, Endpoint: os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"), SampleRatio: 1}
	if value := os.Getenv("OTEL_TRACES_ENABLED"); value != "" {
		var err error
		c.Enabled, err = strconv.ParseBool(value)
		if err != nil {
			return c, fmt.Errorf("OTEL_TRACES_ENABLED: %w", err)
		}
	}
	if value := os.Getenv("OTEL_TRACES_SAMPLE_RATIO"); value != "" {
		var err error
		c.SampleRatio, err = strconv.ParseFloat(value, 64)
		if err != nil {
			return c, fmt.Errorf("OTEL_TRACES_SAMPLE_RATIO: %w", err)
		}
	}
	return c, nil
}

func Init(ctx context.Context, c Config) (func(context.Context) error, error) {
	if c.Service == "" || c.Role == "" {
		return nil, errors.New("tracing service and role are required")
	}
	if c.SampleRatio < 0 || c.SampleRatio > 1 {
		return nil, errors.New("tracing sample ratio must be between 0 and 1")
	}

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	if !c.Enabled {
		return func(context.Context) error { return nil }, nil
	}
	if c.Endpoint == "" {
		return nil, errors.New("OTEL_EXPORTER_OTLP_ENDPOINT is required when tracing is enabled")
	}
	conn, err := grpc.NewClient(c.Endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("connect OTLP: %w", err)
	}

	e := newExporter(conn)
	res, err := resource.New(
		ctx,
		resource.WithAttributes(
			semconv.ServiceName(c.Service),
			attribute.String("service.role", c.Role),
		),
	)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	provider := sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(c.SampleRatio))),
		sdktrace.WithBatcher(e),
	)
	otel.SetTracerProvider(provider)

	return func(ctx context.Context) error {
		shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		return errors.Join(provider.Shutdown(shutdownCtx), conn.Close())
	}, nil
}
