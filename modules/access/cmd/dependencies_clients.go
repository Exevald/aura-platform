package main

import (
	observabilitygrpc "github.com/distributed-programming-2026/lib/observability/middleware/grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"access/internal/access/config"
	clientinfra "access/internal/access/infra/client"
	appregapi "appreg/api/server/internalapi"
	usergroupapi "usergroup/api/server/internalapi"
)

func newUserGroupClient(conf config.Env) (clientinfra.UserGroup, *grpc.ClientConn, error) {
	connection, err := observabilitygrpc.NewClient(conf.Dependencies.UserGroupAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	return clientinfra.NewUserGroup(usergroupapi.NewUsergroupServiceClient(connection), conf.Dependencies.Timeout), connection, nil
}

func newAppRegistryClient(conf config.Env) (clientinfra.AppRegistry, *grpc.ClientConn, error) {
	connection, err := observabilitygrpc.NewClient(conf.Dependencies.AppRegAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	return clientinfra.NewAppRegistry(appregapi.NewAppregServiceClient(connection), conf.Dependencies.Timeout), connection, nil
}
