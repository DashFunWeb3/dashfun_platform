package service

import (
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common_data"
)

type ducAccountProcessor struct {
	accountService *AccountService
}

func (d *ducAccountProcessor) ProcessAccount(username, password string) (*common_data.DashFunAccount, error) {
	acc, err := d.accountService.GetAccountByName(username)
	if err != nil {
		return nil, err
	}
	if acc == nil {
		return nil, apperrors.ErrAccountPasswordIncorrect
	} else {
		if acc.Password != password {
			return nil, apperrors.ErrAccountPasswordIncorrect
		}

		switch acc.Status {
		case common_data.DashFunAccountStatusFrozen:
			return nil, apperrors.ErrAccountFrozen
		case common_data.DashFunAccountStatusDeleted:
			return nil, apperrors.ErrAccountNotFound
		case common_data.DashFunAccountStatusUnvalidated:
			return acc, apperrors.ErrAccountUnvalidated
		}

		return acc, nil
	}
}

func (d *ducAccountProcessor) CheckToken(accountId, token string) (*common_data.DashFunAccount, error) {
	return d.accountService.VerifyAccountToken(accountId, token)
	//acc, err := d.accountService.GetAccountById(accountId)
	//if err != nil {
	//	return nil, err
	//}
	//
	//values, err := url.ParseQuery(token)
	//if err != nil {
	//	return nil, err
	//}
	//
	//accId := values.Get("accountId")
	//if accId != acc.Id {
	//	return nil, apperrors.ErrAccountNotFound
	//}
	//
	//authDateStr := values.Get("auth_date")
	//data := map[string]string{
	//	"accountId":    accId,
	//	"username":     values.Get("username"),
	//	"type":         values.Get("type"),
	//	"auth_date":    authDateStr,
	//	"display_name": values.Get("display_name"),
	//}
	//
	//verified := tools.VerifySignedToken(data, conf.RC().TokenSecret, values.Get("hash"))
	//if !verified {
	//	return nil, apperrors.ErrTokenInvalid
	//}
	//
	//authDate, err := strconv.ParseInt(authDateStr, 10, 64)
	//if err != nil {
	//	return nil, apperrors.ErrTokenInvalid
	//}
	//
	//if time.Now().Unix()-authDate > 86400 {
	//	return nil, apperrors.ErrTokenExpired
	//}
	//
	//return acc, nil
}

func (d *ducAccountProcessor) ResetPassword(username, newPassword string) error {
	acc, err := d.accountService.GetAccountByName(username)
	if err != nil {
		return err
	}
	acc.Password = newPassword
	_, err = d.accountService.UpdateAccount(acc)
	return err
}
func (d *ducAccountProcessor) IsSupportResetPassword() bool {
	return true
}
