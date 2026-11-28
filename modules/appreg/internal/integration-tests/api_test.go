package integration_tests

import (
	appregclient "appreg/api/client"
	internalapi "appreg/api/server/internalapi"
	publicapi "appreg/api/server/publicapi"
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func TestRegistryAPIs(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	client, e := publicapi.NewClientWithResponses("http://" + testEnv.conf.HTTP.Address)
	require.NoError(t, e)
	res, e := client.ListAppsWithResponse(ctx)
	require.NoError(t, e)
	require.Equal(t, http.StatusOK, res.StatusCode())
	require.Len(t, *res.JSON200, 5)
	conn, e := grpc.NewClient(testEnv.conf.GRPC.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, e)
	defer conn.Close()
	list, e := internalapi.NewAppregServiceClient(conn).ListApps(ctx, &internalapi.ListAppsRequest{DefaultEnabledOnly: true})
	require.NoError(t, e)
	require.Len(t, list.Apps, 5)
	app, e := internalapi.NewAppregServiceClient(conn).GetAppByCode(ctx, &internalapi.GetAppByCodeRequest{Code: list.Apps[0].Code})
	require.NoError(t, e)
	require.Equal(t, list.Apps[0].Id, app.Id)
	resolvedID, e := appregclient.FindID(ctx, testEnv.conf.GRPC.Address, list.Apps[0].Code)
	require.NoError(t, e)
	require.Equal(t, app.Id, resolvedID)
	_, e = internalapi.NewAppregServiceClient(conn).GetAppByCode(ctx, &internalapi.GetAppByCodeRequest{Code: "missing"})
	require.Equal(t, codes.NotFound, status.Code(e))
	_, e = internalapi.NewAppregServiceClient(conn).GetAppByCode(ctx, &internalapi.GetAppByCodeRequest{Code: "bad/code"})
	require.Equal(t, codes.InvalidArgument, status.Code(e))
}
