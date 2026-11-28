package client

import (
	"context"
	"errors"
	"time"
	"uuid"

	api "appreg/api/server/internalapi"
	"registerer/internal/registerer/app"
)

func NewAppRegistry(client api.AppregServiceClient, timeout time.Duration) app.Registry {
	return &appRegistry{client: client, timeout: timeout}
}

type appRegistry struct {
	client  api.AppregServiceClient
	timeout time.Duration
}

func (r *appRegistry) DefaultModuleIDs(ctx context.Context) ([]uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	response, err := r.client.ListApps(ctx, &api.ListAppsRequest{DefaultEnabledOnly: true})
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(response.Apps))
	for _, a := range response.Apps {
		id, err2 := uuid.Parse(a.Id)
		if err2 != nil || id == uuid.Nil() {
			return nil, errors.New("invalid app ID")
		}
		if a.DefaultEnabled {
			ids = append(ids, id)
		}
	}
	return ids, nil
}
