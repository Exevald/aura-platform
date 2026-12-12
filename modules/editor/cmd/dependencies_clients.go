package main

import (
	observabilitygrpc "github.com/distributed-programming-2026/lib/observability/middleware/grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	fileinternalapi "filestorage/api/server/internalapi"
	userinternalapi "user/api/server/internalapi"

	"editor/internal/editor/app"
	"editor/internal/editor/config"
	clientinfra "editor/internal/editor/infra/client"
)

func newUserClient(conf config.Env) (app.UserClient, *grpc.ClientConn, error) {
	c, err := observabilitygrpc.NewClient(conf.Dependencies.UserAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	return clientinfra.NewUser(userinternalapi.NewUserServiceClient(c), conf.Dependencies.Timeout), c, nil
}

func newFilestorageClient(conf config.Env) (app.FileStorage, *grpc.ClientConn, error) {
	c, err := observabilitygrpc.NewClient(conf.Dependencies.FilestorageAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	return clientinfra.NewFilestorage(fileinternalapi.NewFilestorageServiceClient(c), conf.Dependencies.Timeout), c, nil
}
