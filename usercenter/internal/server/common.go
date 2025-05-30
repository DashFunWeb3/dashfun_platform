package server

import (
	"context"
	"errors"
	accountService "github.com/dashfun_web3/api_proto/gen/accountservice/v1"
	healthservice "github.com/dashfun_web3/api_proto/gen/healthservice/v1"
	userservice "github.com/dashfun_web3/api_proto/gen/userservice/v1"
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common_data"
	"github.com/google/wire"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

var ProviderSet = wire.NewSet(NewGRPCServer, NewUserService, NewHealthService, NewAccountService)

func NewGRPCServer(userServer *UserService, healthServer *HealthService, accountServer *AccountService) *grpc.Server {
	s := grpc.NewServer()
	userservice.RegisterUserServiceServer(s, userServer)
	healthservice.RegisterHealthServiceServer(s, healthServer)
	accountService.RegisterAccountServiceServer(s, accountServer)
	return s
}

func GetAuthDataFromContext(ctx context.Context) (from common_data.DashFunUserFrom, authData string, err error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return 0, "", errors.New("metadata not found")
	}
	authMethod := md["method"]
	authToken := md["token"]

	if len(authMethod) == 0 || len(authToken) == 0 {
		return 0, "", apperrors.ErrAuthMetadataNotFound
	}

	method := authMethod[0]
	authData = authToken[0]

	switch method {
	case "tma":
		from = common_data.DF_UserFrom_TG
	case "duc":
		from = common_data.DF_UserFrom_UserCenter
	default:
		return 0, "", apperrors.ErrUnknownChannel
	}

	return from, authData, nil
}

func NewAuthDataOutgoingContext(method, token string) context.Context {
	md := metadata.Pairs("method", method, "token", token)
	return metadata.NewOutgoingContext(context.Background(), md)
}
