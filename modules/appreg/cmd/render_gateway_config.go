package main

import (
	"appreg/internal/appreg/catalogue"
	"appreg/internal/appreg/gatewayconfig"
	"context"
	"errors"
	"os"

	"github.com/urfave/cli/v3"
)

func (a *application) renderGatewayConfigCmd() *cli.Command {
	return &cli.Command{
		Name: "render-gateway-config",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "catalogue", Value: "config/apps.yaml", Sources: cli.EnvVars("APPREG_CATALOGUE_PATH")},
			&cli.StringFlag{Name: "output"},
			&cli.StringFlag{Name: "base-domain"},
		},
		Action: func(_ context.Context, c *cli.Command) error {
			if c.String("output") == "" || c.String("base-domain") == "" {
				return errors.New("output and base-domain are required")
			}
			apps, err := catalogue.Load(c.String("catalogue"))
			if err != nil {
				return err
			}
			data, err := gatewayconfig.Render(apps, c.String("base-domain"))
			if err != nil {
				return err
			}
			if c.String("output") == "-" {
				_, err = os.Stdout.Write(data)
				return err
			}
			return gatewayconfig.Write(c.String("output"), data)
		},
	}
}
