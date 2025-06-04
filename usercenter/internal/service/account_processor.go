package service

import (
	"github.com/dashfun_web3/common_data"
)

type AccountProcessor interface {
	ProcessAccount(username, password string) (*common_data.DashFunAccount, error)
	CheckToken(accountId, token string) (*common_data.DashFunAccount, error)
	IsSupportResetPassword() bool
	ResetPassword(username, newPassword string) error
}

func GetProcessor(accountService *AccountService, accType common_data.DashFunAccountType) AccountProcessor {
	switch accType {
	case common_data.DashFunAccountTypeTelegram:
		return &tgWebAccountProcessor{accountService: accountService}
	case common_data.DashFunAccountTypeEmail:
		return &ducAccountProcessor{accountService: accountService}
	case common_data.DashFunAccountTypeAppleId:
		return &appleAccountProcessor{accountService: accountService}
	default:
		return &ducAccountProcessor{accountService: accountService}
	}
}
