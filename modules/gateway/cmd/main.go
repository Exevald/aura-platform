package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/distributed-programming-2026/gateway/internal/gateway/config"
	"github.com/distributed-programming-2026/lib/runtime"
	"github.com/urfave/cli/v3"
)

func main() {
	if err := run(); err != nil {
		slog.Error("gateway stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	shutdownTracing, err := runtime.InitTracing(ctx, "gateway", os.Args)
	if err != nil {
		return err
	}
	defer runtime.ShutdownTracing(shutdownTracing)
	return command().Run(ctx, os.Args)
}

func command() *cli.Command {
	return &cli.Command{
		Name:           "gateway",
		Usage:          "Go gateway with external interceptor processing",
		DefaultCommand: "service",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "config", Value: "config", Usage: "YAML file or directory", Sources: cli.EnvVars("GATEWAY_CONFIG")},
			&cli.StringFlag{Name: "generated-config", Usage: "generated YAML file", Sources: cli.EnvVars("GATEWAY_GENERATED_CONFIG")},
			&cli.BoolFlag{Name: "check-config", Usage: "validate configuration and exit"},
		},
		Commands: []*cli.Command{
			{Name: "service", Usage: "start proxy and health listeners", Action: func(ctx context.Context, c *cli.Command) error {
				conf, err := loadConfig(c)
				if err != nil {
					return err
				}
				if c.Bool("check-config") {
					_, err = fmt.Fprintln(c.Writer, "configuration valid")
					return err
				}
				return serve(ctx, conf)
			}},
			{Name: "check-config", Usage: "validate configuration and exit", Action: func(_ context.Context, c *cli.Command) error {
				if _, err := loadConfig(c); err != nil {
					return err
				}
				_, err := fmt.Fprintln(c.Writer, "configuration valid")
				return err
			}},
		},
	}
}

func loadConfig(c *cli.Command) (*config.Config, error) {
	paths := []string{c.String("config")}
	if generated := c.String("generated-config"); generated != "" {
		paths = append(paths, generated)
	}
	return config.Load(paths...)
}
