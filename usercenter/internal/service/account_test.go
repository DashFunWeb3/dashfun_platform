package service

import (
	"context"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/usercenter/internal/conf"
	"github.com/dashfun_web3/usercenter/internal/repo"
	"testing"
)

// TestCreateAccount 测试账户创建
func TestCreateAccount(t *testing.T) {
	accountService, err := initAccountService()
	if err != nil {
		t.Fatalf(err.Error())
	}

	_, err = accountService.CreateEmailAccount("tt@nexgami.com", "123!@#123!@#")
	if err != nil {
		t.Fatalf(err.Error())
	}
}

func TestSendEmail(t *testing.T) {
	accountService, err := initAccountService()
	if err != nil {
		t.Fatalf(err.Error())
	}

	code, err := accountService.RequestSendVerifyEmail("tt@nexgami.com")
	if err != nil {
		t.Fatalf(err.Error())
	}

	_, err = accountService.VerifyEmailCode("tt@nexgami.com", code)
	if err != nil {
		t.Fatalf(err.Error())
	}
}

func TestLogin(t *testing.T) {
	accountService, err := initAccountService()
	if err != nil {
		t.Fatalf(err.Error())
	}

	account, err := accountService.AccountLogin("tt@nexgami.com", "123!@#123!@#")
	if err != nil {
		t.Fatalf(err.Error())
	}

	loginToken := accountService.MakeAccountToken(account)
	t.Logf("Login token: %s", loginToken)
}

func initAccountService() (*AccountService, error) {
	err := conf.LoadConfig()
	if err != nil {
		return nil, err
	}
	ctx := context.TODO()
	schedule := tools.NewScheduler(ctx)

	accountRepo := repo.NewAccountRepo()
	verifyCodeService := NewVerifyCodeService(schedule)
	pinPointService := NewPinPointService()
	accountService := NewAccountService(accountRepo, verifyCodeService, pinPointService)
	return accountService, nil
}
