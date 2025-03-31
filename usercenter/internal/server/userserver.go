package server

import (
	"context"
	"github.com/dashfun_web3/api_proto"
	"github.com/dashfun_web3/api_proto/gen/common"
	"github.com/dashfun_web3/api_proto/gen/userservice/v1"
	"github.com/dashfun_web3/usercenter/internal/service"
	"google.golang.org/protobuf/types/known/emptypb"
)

type UserService struct {
	v1.UnimplementedUserServiceServer
	userService    *service.UserService ``
	sessionService *service.SessionService
}

func NewUserService(userService *service.UserService, sessionService *service.SessionService) *UserService {
	return &UserService{userService: userService, sessionService: sessionService}
}

func (s *UserService) Login(ctx context.Context, req *v1.LoginRequest) (*v1.LoginResponse, error) {
	from, authData, err := GetAuthDataFromContext(ctx)
	login, err := s.userService.UserLogin(from, authData, req.ReferrerId)
	if err != nil {
		return nil, err
	}
	return &v1.LoginResponse{
		User: api_proto.DashFunUserToPb(login.User),
	}, nil
}

func (s *UserService) HeartBeat(ctx context.Context, empty *emptypb.Empty) (*emptypb.Empty, error) {
	from, authData, err := GetAuthDataFromContext(ctx)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, s.userService.UserHeartbeat(from, authData)
}

func (s *UserService) GetUser(ctx context.Context, req *v1.GetUserRequest) (*common.DashFunUserPb, error) {
	user, err := s.userService.GetDashFunUser(req.UserId)
	if err != nil {
		return nil, err
	}
	return api_proto.DashFunUserToPb(user), nil
}
