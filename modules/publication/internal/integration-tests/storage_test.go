package integration_tests

import (
	"errors"
	"publication/internal/publication/app/service"
	storemysql "publication/internal/publication/infra/mysql/storage"
	"testing"

	"publication/internal/publication/app/model"
	"uuid"

	"github.com/stretchr/testify/require"
)

func TestReleaseStoreRejectsStaleRevision(t *testing.T) {
	store := &storemysql.ReleaseStore{Client: testEnv.connector.TransactionalClient()}
	initial := model.Release{
		ID: uuid.New(), OwnerID: uuid.New(), WorkspaceID: uuid.New(),
		DocumentID: uuid.New(), IdempotencyKey: uuid.New().String(),
		ExpectedVersion: 1, Status: model.ReleasePending,
	}
	err := store.Store(t.Context(), initial)
	require.NoError(t, err)
	created, err := store.Get(t.Context(), service.ReleaseByID{ID: initial.ID})
	require.NoError(t, err)
	require.Equal(t, int64(1), created.Revision)
	byKey, err := store.Get(t.Context(), service.ReleaseByIdempotency{OwnerID: initial.OwnerID, Key: initial.IdempotencyKey})
	require.NoError(t, err)
	require.Equal(t, created, byKey)

	stale := created
	created.Title = "new title"
	err = store.Store(t.Context(), created)
	require.NoError(t, err)
	updated, err := store.Get(t.Context(), service.ReleaseByID{ID: created.ID})
	require.NoError(t, err)
	require.Equal(t, int64(2), updated.Revision)

	stale.Title = "old title"
	err = store.Store(t.Context(), stale)
	require.True(t, errors.Is(err, service.ErrConflict), "expected revision conflict, got %v", err)
	got, err := store.Get(t.Context(), service.ReleaseByID{ID: created.ID})
	require.NoError(t, err)
	require.Equal(t, "new title", got.Title)
}
