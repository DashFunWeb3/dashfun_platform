package server

import (
	"context"
	"github.com/dashfun_web3/api_proto"
	"github.com/dashfun_web3/api_proto/gen/common"
	"github.com/dashfun_web3/api_proto/gen/userservice/v1"
	"github.com/dashfun_web3/common_data"
	"github.com/dashfun_web3/usercenter/internal/service"
	"google.golang.org/protobuf/types/known/emptypb"
)

type UserService struct {
	v1.UnimplementedUserServiceServer
	userService    *service.UserService
	sessionService *service.SessionService
	avatarService  *service.AvatarService
}

func NewUserService(userService *service.UserService, sessionService *service.SessionService, avatarService *service.AvatarService) *UserService {
	return &UserService{userService: userService, sessionService: sessionService, avatarService: avatarService}
}

func (s *UserService) Login(ctx context.Context, req *v1.LoginRequest) (*v1.LoginResponse, error) {
	from, authData, err := GetAuthDataFromContext(ctx)
	user, ci, newCreate, err := s.userService.UserLogin(from, authData, req.ReferrerId, req.AutoCreate)
	if err != nil {
		return nil, err
	}
	userPb := api_proto.DashFunUserToPb(user, newCreate)
	userPb.ChannelId = ci.GetChannelId()
	return &v1.LoginResponse{
		User: userPb,
	}, nil
}

func (s *UserService) GetUserChannelId(ctx context.Context, req *v1.GetUserChannelIdRequest) (*v1.GetUserChannelIdResponse, error) {
	channelId, err := s.userService.GetUserChannelId(req.UserId, common_data.DashFunUserFrom(req.From))
	if err != nil {
		return nil, err
	}
	return &v1.GetUserChannelIdResponse{
		ChannelId: channelId,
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
	return api_proto.DashFunUserToPb(user, false), nil
}

func (s *UserService) GetUserByAuth(ctx context.Context, req *v1.GetUserByAuthRequest) (*common.DashFunUserPb, error) {
	from, authData, err := GetAuthDataFromContext(ctx)
	if err != nil {
		return nil, err
	}
	user, channel, err := s.userService.GetUserByAuthData(from, authData, req.OnlineOnly)
	if err != nil {
		return nil, err
	}

	userPb := api_proto.DashFunUserToPb(user, false)
	userPb.ChannelId = channel.GetChannelId()

	return userPb, nil
}

func (s *UserService) GetUserAvatar(ctx context.Context, req *v1.GetUserAvatarRequest) (*v1.GetUserAvatarResponse, error) {
	avatar, err := s.avatarService.GetAvatar(req.UserId)
	return &v1.GetUserAvatarResponse{
		Avatar: avatar,
	}, err
}

func (s *UserService) CreateUser(ctx context.Context, req *v1.CreateUserRequest) (*v1.CreateUserResponse, error) {
	user, err := s.userService.CreateUser(common_data.DashFunUserFrom(req.From), req.Username)
	if err != nil {
		return nil, err
	}
	return &v1.CreateUserResponse{
		User: api_proto.DashFunUserToPb(user, true),
	}, nil
}

func (s *UserService) GetUsersFrom(ctx context.Context, req *v1.GetUserFromRequest) (*v1.GetUserFromResponse, error) {
	users, err := s.userService.GetUsersFrom(common_data.DashFunUserFrom(req.From))
	if err != nil {
		return nil, err
	}
	userPbs := make([]*common.DashFunUserPb, 0)
	for _, user := range users {
		userPbs = append(userPbs, api_proto.DashFunUserToPb(user, false))

	}
	return &v1.GetUserFromResponse{
		Users: userPbs,
	}, nil
}
