package server

import (
	"context"
	v1 "github.com/dashfun_web3/api_proto/gen/healthservice/v1"
)

type HealthService struct {
	v1.UnimplementedHealthServiceServer
}

func NewHealthService() *HealthService {
	return &HealthService{}
}

func (s *HealthService) Ping(ctx context.Context, req *v1.PingRequest) (*v1.PingResponse, error) {
	return &v1.PingResponse{}, nil
}
