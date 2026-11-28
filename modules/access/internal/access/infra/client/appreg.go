package client

import (
	"access/internal/access/app"
	api "appreg/api/server/internalapi"
	"context"
	"time"
	"uuid"
)

type AppRegistry interface {
	List(context.Context) ([]app.Module, error)
}

type appRegistry struct {
	client  api.AppregServiceClient
	timeout time.Duration
}

func NewAppRegistry(c api.AppregServiceClient, t time.Duration) AppRegistry {
	return &appRegistry{c, t}
}

func (c *appRegistry) List(ctx context.Context) ([]app.Module, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	response, err := c.client.ListApps(ctx, &api.ListAppsRequest{})
	if err != nil {
		return nil, err
	}
	out := make([]app.Module, 0, len(response.Apps))
	for _, v := range response.Apps {
		id, err := uuid.Parse(v.Id)
		if err != nil {
			return nil, err
		}
		out = append(out, app.Module{ID: id, Code: v.Code, Name: v.Name, FrontendRoute: v.FrontendRoute})
	}
	return out, nil
}
