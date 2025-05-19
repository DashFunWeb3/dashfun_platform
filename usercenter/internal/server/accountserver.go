package server

import (
	"context"
	"github.com/dashfun_web3/api_proto/gen/accountservice/v1"
	"github.com/dashfun_web3/usercenter/internal/service"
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
		Type:      int32(account.Type),
	}, nil
}

func (s *AccountService) AccountLogin(ctx context.Context, req *v1.AccountLoginRequest) (*v1.AccountLoginResponse, error) {
	account, err := s.accountService.GetAccountByName(req.Username)
	if err != nil {
		return nil, err
	}

	return &v1.AccountLoginResponse{
		AccountId: account.Id,
		Status:    int32(account.Status),
	}, nil
}
