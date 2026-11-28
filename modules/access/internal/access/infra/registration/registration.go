package registration

import (
	"context"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/distributed-programming-2026/lib/xa"

	"access/internal/access/app"
	"access/internal/access/domain/model"
	"access/internal/access/domain/service"
	"access/internal/access/infra/mysql/repository"
)

type registrationParticipant struct {
	manager           *xa.Manager
	dispatcherFactory app.DispatcherFactory
}

func New(manager *xa.Manager, factory app.DispatcherFactory) app.RegistrationParticipant {
	return &registrationParticipant{manager: manager, dispatcherFactory: factory}
}

func (p *registrationParticipant) Prepare(
	ctx context.Context,
	transactionID,
	userID uuid.UUID,
	moduleIDs []uuid.UUID,
) error {
	return p.manager.Prepare(
		ctx,
		accessXID(transactionID),
		func(xaCtx context.Context, client mysql.ClientContext) error {
			svc := service.NewModuleAccessService(repository.NewModuleAccessRepository(xaCtx, client), p.dispatcherFactory.NewDispatcher(xaCtx))
			for _, moduleID := range moduleIDs {
				if _, err := svc.CreateWithSource(userID, moduleID, model.EffectAllow, "registration"); err != nil {
					return err
				}
			}
			return nil
		},
	)
}

func (p *registrationParticipant) Commit(ctx context.Context, transactionID uuid.UUID) error {
	return p.manager.Commit(ctx, accessXID(transactionID))
}

func (p *registrationParticipant) Rollback(ctx context.Context, transactionID uuid.UUID) error {
	return p.manager.Rollback(ctx, accessXID(transactionID))
}

func accessXID(transactionID uuid.UUID) xa.XID {
	return xa.XID{GlobalID: transactionID.String(), Branch: "access"}
}
