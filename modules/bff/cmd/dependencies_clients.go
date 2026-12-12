package main

import (
	observabilitygrpc "github.com/distributed-programming-2026/lib/observability/middleware/grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"bff/internal/bff/app"
	"bff/internal/bff/config"
	clientinfra "bff/internal/bff/infra/client"
	userinternalapi "user/api/server/internalapi"
)

func newUserClient(conf config.Env) (app.UserClient, *grpc.ClientConn, error) {
	connection, err := observabilitygrpc.NewClient(conf.Dependencies.UserAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	return clientinfra.NewUser(userinternalapi.NewUserServiceClient(connection), conf.Dependencies.Timeout), connection, nil
}
