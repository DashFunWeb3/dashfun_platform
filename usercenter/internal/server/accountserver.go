package server

import (
	"context"
	"errors"
	"github.com/dashfun_web3/api_proto/gen/accountservice/v1"
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common_data"
	"github.com/dashfun_web3/usercenter/internal/service"
	"google.golang.org/protobuf/types/known/emptypb"
)

type AccountService struct {
	v1.UnimplementedAccountServiceServer
	accountService *service.AccountService
}

func NewAccountService(accountService *service.AccountService) *AccountService {
	return &AccountService{accountService: accountService}
}

func (s *AccountService) CreateAccount(ctx context.Context, req *v1.CreateAccRequest) (*v1.CreateAccResponse, error) {
	account, err := s.accountService.CreateEmailAccount(req.Username, req.Password)
	if err != nil {
		return nil, err
	}

	return &v1.CreateAccResponse{
		AccountId: account.Id,
		Username:  account.Username,
		Type:      int32(account.Type),
	}, nil
}

func (s *AccountService) AccountLogin(ctx context.Context, req *v1.AccountLoginRequest) (*v1.AccountLoginResponse, error) {
	account, err := s.accountService.AccountLogin(req.Username, req.Password, common_data.DashFunAccountType(req.Type))
	if err != nil {
		if errors.Is(err, apperrors.ErrAccountUnvalidated) && account != nil {
			//需要验证邮箱，下发没有登陆token的账号信息
			return makeLoginResponse(account, ""), nil
		}
		return nil, err
	}
	loginToken := s.accountService.MakeAccountToken(account)
	return makeLoginResponse(account, loginToken), nil
}

func (s *AccountService) RequestSendVerifyEmail(ctx context.Context, req *v1.AccRequest) (*emptypb.Empty, error) {
	_, err := s.accountService.RequestSendVerifyEmailById(req.AccountId)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *AccountService) VerifyEmail(ctx context.Context, req *v1.VerifyEmailRequest) (*v1.AccountLoginResponse, error) {
	account, err := s.accountService.VerifyEmailCodeById(req.AccountId, req.VerifyCode)
	if err != nil {
		return nil, err
	}

	//如果验证成功了，直接派发login token

	loginToken := s.accountService.MakeAccountToken(account)

	return makeLoginResponse(account, loginToken), nil
}

func (s *AccountService) CheckToken(ctx context.Context, req *v1.CheckTokenRequest) (*v1.AccountLoginResponse, error) {
	account, err := s.accountService.CheckToken(req.AccountId, req.Token, common_data.DashFunAccountType(req.Type))
	if err != nil {
		return nil, err
	}

	loginToken := s.accountService.MakeAccountToken(account)
	return makeLoginResponse(account, loginToken), nil
}

func (s *AccountService) DeleteAccount(ctx context.Context, req *v1.DeleteAccountRequest) (*emptypb.Empty, error) {
	_, err := s.accountService.CheckToken(req.AccountId, req.Token, common_data.DashFunAccountType(req.Type))
	if err != nil {
		return nil, err
	}
	err = s.accountService.DeleteAccount(req.AccountId)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *AccountService) RequestResetPassword(ctx context.Context, req *v1.ResetPasswordCheck) (*emptypb.Empty, error) {
	_, err := s.accountService.RequestResetPassword(req.Username, common_data.DashFunAccountType(req.Type))
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *AccountService) ResetPassword(ctx context.Context, req *v1.ResetPasswordReset) (*emptypb.Empty, error) {
	err := s.accountService.ResetPassword(req.Username, req.Code, req.Password, common_data.DashFunAccountType(req.Type))
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func makeLoginResponse(account *common_data.DashFunAccount, loginToken string) *v1.AccountLoginResponse {
	return &v1.AccountLoginResponse{
		AccountId:   account.Id,
		Username:    account.Username,
		Status:      int32(account.Status),
		Type:        int32(account.Type),
		Token:       loginToken,
		DisplayName: account.DisplayName,
	}
}
