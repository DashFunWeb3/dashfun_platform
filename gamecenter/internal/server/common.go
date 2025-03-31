package server

import (
	"github.com/google/wire"
	"google.golang.org/grpc"
)

var ProviderSet = wire.NewSet(NewGRPCServer)

func NewGRPCServer() *grpc.Server {
	s := grpc.NewServer()
	//pb.RegisterUserServiceServer(s, userServer)
	return s
}
