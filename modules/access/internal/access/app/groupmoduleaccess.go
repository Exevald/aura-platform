package app

import (
	"context"
	"time"
	"uuid"

	accessevents "access/api/events"
	"access/internal/access/domain/model"
	"access/internal/access/domain/service"
)

type Module struct {
	ID            uuid.UUID
	Code          string
	Name          string
	FrontendRoute string
}

type ModuleShareSpec struct {
	ShareID     uuid.UUID
	ModuleID    uuid.UUID
	GroupID     uuid.UUID
	OwnerUserID uuid.UUID
}

func (s *moduleAccessService) groupModuleAccessService(
	ctx context.Context,
	provider RepositoryProvider,
) *service.GroupModuleAccessService {
	return service.NewGroupModuleAccessService(
		provider.ModuleAccess(ctx),
		provider.ModuleShareOperation(ctx),
		s.dispatcherFactory.NewDispatcher(ctx),
	)
}

func (s *moduleAccessService) GrantGroupModuleAccess(
	ctx context.Context,
	spec ModuleShareSpec,
	members []uuid.UUID,
) error {
	return s.unit.Execute(ctx, func(p RepositoryProvider) error {
		return s.groupModuleAccessService(ctx, p).Grant(model.ModuleShare{
			ShareID:     spec.ShareID,
			ModuleID:    spec.ModuleID,
			GroupID:     spec.GroupID,
			OwnerUserID: spec.OwnerUserID,
		}, members)
	})
}

func (s *moduleAccessService) RejectGroupModuleAccess(ctx context.Context, spec ModuleShareSpec, reason string) error {
	return s.unit.Execute(ctx, func(_ RepositoryProvider) error {
		return s.dispatcherFactory.NewDispatcher(ctx).Dispatch(newRejected(spec, reason))
	})
}

func (s *moduleAccessService) CancelGroupModuleAccess(
	ctx context.Context,
	shareID,
	moduleID,
	groupID uuid.UUID,
	reason string,
) error {
	return s.unit.Execute(ctx, func(p RepositoryProvider) error {
		return s.groupModuleAccessService(ctx, p).Cancel(shareID, moduleID, groupID, reason)
	})
}

func (s *moduleAccessService) ChangeGroupMembership(ctx context.Context, groupID, userID uuid.UUID, added bool) error {
	return s.unit.Execute(ctx, func(p RepositoryProvider) error {
		return s.groupModuleAccessService(ctx, p).Membership(groupID, userID, added)
	})
}

func (s *moduleAccessService) DeleteGroupModuleAccess(ctx context.Context, groupID uuid.UUID) error {
	return s.unit.Execute(ctx, func(p RepositoryProvider) error {
		return s.groupModuleAccessService(ctx, p).DeleteGroup(groupID)
	})
}

func (s *moduleAccessService) ListGroupModuleAccess(
	ctx context.Context,
	ownerID uuid.UUID,
) (out []model.ModuleShare, err error) {
	err = s.unit.Execute(ctx, func(p RepositoryProvider) error {
		out, err = p.ModuleShareOperation(ctx).ListByOwner(ownerID)
		return err
	})
	return
}

func (s *moduleAccessService) SetGroupModules(
	ctx context.Context,
	ownerID,
	groupID uuid.UUID,
	moduleIDs,
	members []uuid.UUID,
) (out []model.ModuleShare, err error) {
	desired := desiredModules(moduleIDs)
	err = s.unit.Execute(ctx, func(p RepositoryProvider) error {
		operations, listErr := p.ModuleShareOperation(ctx).ListByGroup(groupID)
		if listErr != nil {
			return listErr
		}
		active := activeModules(operations, ownerID)
		if addsModulesToEmptyGroup(desired, active, members) {
			return model.ErrEmptyGroup
		}
		out, err = s.replaceGroupModules(ctx, p, ownerID, groupID, desired, active, members)
		return err
	})
	return out, err
}

func desiredModules(moduleIDs []uuid.UUID) map[uuid.UUID]struct{} {
	desired := make(map[uuid.UUID]struct{}, len(moduleIDs))
	for _, moduleID := range moduleIDs {
		desired[moduleID] = struct{}{}
	}
	return desired
}

func activeModules(operations []model.ModuleShare, ownerID uuid.UUID) map[uuid.UUID]model.ModuleShare {
	active := make(map[uuid.UUID]model.ModuleShare, len(operations))
	for _, operation := range operations {
		if operation.OwnerUserID == ownerID {
			active[operation.ModuleID] = operation
		}
	}
	return active
}

func addsModulesToEmptyGroup(
	desired map[uuid.UUID]struct{},
	active map[uuid.UUID]model.ModuleShare,
	members []uuid.UUID,
) bool {
	if len(members) != 0 {
		return false
	}
	for moduleID := range desired {
		if _, exists := active[moduleID]; !exists {
			return true
		}
	}
	return false
}

func (s *moduleAccessService) replaceGroupModules(
	ctx context.Context,
	p RepositoryProvider,
	ownerID,
	groupID uuid.UUID,
	desired map[uuid.UUID]struct{},
	active map[uuid.UUID]model.ModuleShare,
	members []uuid.UUID,
) ([]model.ModuleShare, error) {
	groupService := s.groupModuleAccessService(ctx, p)
	for moduleID, operation := range active {
		if _, keep := desired[moduleID]; !keep {
			err := groupService.Cancel(
				operation.ShareID,
				operation.ModuleID,
				operation.GroupID,
				"revoked_by_owner",
			)
			if err != nil {
				return nil, err
			}
		}
	}
	result := make([]model.ModuleShare, 0, len(desired))
	for moduleID := range desired {
		if operation, exists := active[moduleID]; exists {
			result = append(result, operation)
			continue
		}
		operation := model.ModuleShare{
			ShareID:     uuid.New(),
			ModuleID:    moduleID,
			GroupID:     groupID,
			OwnerUserID: ownerID,
		}
		if err := groupService.Grant(operation, members); err != nil {
			return nil, err
		}
		stored, err := p.ModuleShareOperation(ctx).Find(operation.ShareID)
		if err != nil {
			return nil, err
		}
		result = append(result, stored)
	}
	return result, nil
}

func newRejected(spec ModuleShareSpec, reason string) *accessevents.GroupModuleAccessRejected {
	return &accessevents.GroupModuleAccessRejected{
		ShareId:        spec.ShareID.String(),
		ModuleId:       spec.ModuleID.String(),
		GroupId:        spec.GroupID.String(),
		Reason:         reason,
		OccurredAtUnix: time.Now().UTC().Unix(),
	}
}
