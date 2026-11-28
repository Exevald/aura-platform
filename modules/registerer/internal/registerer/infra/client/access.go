package client

import (
	api "access/api/server/internalapi"
	"context"
	"registerer/internal/registerer/app"
	"time"
	"uuid"
)

func NewAccess(client api.ModuleAccessServiceClient, duration time.Duration) app.AccessAdapter {
	return &accessClient{client, duration}
}

type accessClient struct {
	client  api.ModuleAccessServiceClient
	timeout time.Duration
}

func (c *accessClient) PrepareRegistration(ctx context.Context, tx, user uuid.UUID, moduleIDs []uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	ids := make([]string, 0, len(moduleIDs))
	for _, id := range moduleIDs {
		ids = append(ids, id.String())
	}
	_, e := c.client.PrepareModuleAccessRegistration(
		ctx,
		&api.PrepareModuleAccessRegistrationRequest{
			TransactionId: tx.String(),
			UserId:        user.String(),
			ModuleIds:     ids,
		})
	return e
}

func (c *accessClient) CommitRegistration(ctx context.Context, tx uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	_, e := c.client.CommitModuleAccessRegistration(ctx, &api.RegistrationTransactionRequest{TransactionId: tx.String()})
	return e
}

func (c *accessClient) RollbackRegistration(ctx context.Context, tx uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	_, e := c.client.RollbackModuleAccessRegistration(ctx, &api.RegistrationTransactionRequest{TransactionId: tx.String()})
	return e
}
