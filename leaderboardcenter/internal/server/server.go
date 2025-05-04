package server

import (
	leaderboardV1 "github.com/dashfun_web3/api_proto/gen/leaderboardservice/v1"
	"github.com/google/wire"
	"google.golang.org/grpc"
)

func NewGrpcServer(lbServer *LeaderboardServer) *grpc.Server {
	s := grpc.NewServer()
	leaderboardV1.RegisterLeaderboardServiceServer(s, lbServer)
	return s
}

var ProviderSet = wire.NewSet(NewGrpcServer, NewLeaderboardServer)
