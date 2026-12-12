package runtime

import (
	"context"

	"github.com/distributed-programming-2026/lib/observability/tracing"
)

func InitTracing(ctx context.Context, service string, args []string) (func(context.Context) error, error) {
	role := "service"
	if service == "gateway" {
		role = "gateway"
	}
	for _, arg := range args {
		switch arg {
		case "message-handler", "worker":
			role = arg
		}
	}
	tracingConfig, err := tracing.FromEnv(service, role)
	if err != nil {
		return nil, err
	}
	return tracing.Init(ctx, tracingConfig)
}

func ShutdownTracing(shutdown func(context.Context) error) {
	if shutdown != nil {
		_ = shutdown(context.Background())
	}
}
