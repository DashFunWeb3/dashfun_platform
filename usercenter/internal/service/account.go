package service

import (
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common/snowflake"
	"github.com/dashfun_web3/common_data"
	"github.com/dashfun_web3/usercenter/internal/repo"
	"strconv"
	"time"
)

type AccountService struct {
	idGen       *snowflake.Worker
	accountRepo repo.AccountRepo
}

func NewAccountService(accountRepo repo.AccountRepo) *AccountService {
	s := &AccountService{
		idGen:       snowflake.Must(snowflake.GetWorker(common_data.WorkerAccountId)),
		accountRepo: accountRepo,
	}
	return s
}

func (s *AccountService) newAccountId() string {
	id := s.idGen.NextId()
	return "AC" + strconv.FormatInt(id, 36)
}

func (s *AccountService) CreateEmailAccount(username, password string) (*common_data.DashFunAccount, error) {
	existed, err := s.accountRepo.GetAccountByName(username)
	if err != nil {
		return nil, err
	}
	if existed != nil {
		return nil, apperrors.ErrAccountAlreadyExists
	}

	account := &common_data.DashFunAccount{
		Id:         s.newAccountId(),
		Type:       common_data.DashFunAccountTypeEmail,
		Username:   username,
		Password:   password,
		CreateTime: time.Now().UnixMilli(),
		Status:     common_data.DashFunAccountStatusNormal,
	}

	account, err = s.accountRepo.SaveOrUpdate(account)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (s *AccountService) GetAccountByName(name string) (*common_data.DashFunAccount, error) {
	acc, err := s.accountRepo.GetAccountByName(name)
	if err != nil {
		return nil, err
	}
	if acc == nil {
		return nil, apperrors.ErrAccountNotFound
	} else {
		return acc, nil
	}
}

func (s *AccountService) AccountLogin(username, password string) (*common_data.DashFunAccount, error) {
	acc, err := s.accountRepo.GetAccountById(username)
	if err != nil {
		return nil, err
	}
	if acc == nil {
		return nil, apperrors.ErrAccountPasswordIncorrect
	} else {
		if acc.Password != password {
			return nil, apperrors.ErrAccountPasswordIncorrect
		}
		return acc, nil
	}
}
