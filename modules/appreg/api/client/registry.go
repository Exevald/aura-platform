package client

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	api "appreg/api/server/internalapi"
)

func FindID(ctx context.Context, address, code string) (string, error) {
	connection, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return "", err
	}
	defer connection.Close()
	client := api.NewAppregServiceClient(connection)
	for range 30 {
		callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		response, err2 := client.GetAppByCode(callCtx, &api.GetAppByCodeRequest{Code: code})
		cancel()
		if err2 == nil {
			if response.Id == "" {
				return "", fmt.Errorf("app registry returned empty ID for %q", code)
			}
			return response.Id, nil
		}
		if status.Code(err2) != codes.Unavailable && status.Code(err2) != codes.DeadlineExceeded {
			return "", err2
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return "", fmt.Errorf("app registry unavailable at %s", address)
}
