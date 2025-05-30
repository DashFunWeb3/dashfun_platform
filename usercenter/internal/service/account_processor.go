package service

import (
	"encoding/json"
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common_data"
	"github.com/dashfun_web3/usercenter/internal/conf"
	"net/url"
	"strconv"
	"time"
)

type AccountProcessor interface {
	ProcessAccount(username, password string) (*common_data.DashFunAccount, error)
	CheckToken(accountId, token string) (*common_data.DashFunAccount, error)
	IsSupportResetPassword() bool
	ResetPassword(username, newPassword string) error
}

type tgWebAccountProcessor struct {
	accountService *AccountService
}

type tgWebAccount struct {
	Id        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
	PhotoUrl  string `json:"photo_url"`
	AuthDate  int64  `json:"auth_date"`
	Hash      string `json:"hash"`
}

func (t *tgWebAccountProcessor) ProcessAccount(username, password string) (*common_data.DashFunAccount, error) {
	tgAccount := &tgWebAccount{}
	unmarshalErr := json.Unmarshal([]byte(password), tgAccount)
	if unmarshalErr != nil {
		return nil, apperrors.ErrTokenInvalid
	}
	data := map[string]string{
		"id":         strconv.FormatInt(tgAccount.Id, 10),
		"first_name": tgAccount.FirstName,
		"last_name":  tgAccount.LastName,
		"username":   tgAccount.Username,
		"photo_url":  tgAccount.PhotoUrl,
		"auth_date":  strconv.FormatInt(tgAccount.AuthDate, 10),
	}

	hash := tools.GenerateSignedToken(data, conf.RC().TelegramCfg.Token)
	if hash != tgAccount.Hash {
		return nil, apperrors.ErrTokenInvalid
	}

	//tg账号暂时本地不做保存，直接构造Account
	return &common_data.DashFunAccount{
		Id:          strconv.FormatInt(tgAccount.Id, 10),
		Type:        common_data.DashFunAccountTypeTelegram,
		Username:    tgAccount.Username,
		Password:    password,
		Email:       "",
		CreateTime:  time.Now().UnixMilli(),
		Status:      common_data.DashFunAccountStatusNormal,
		DisplayName: tgAccount.FirstName + " " + tgAccount.LastName,
	}, nil
}

func (t *tgWebAccountProcessor) CheckToken(accountId, token string) (*common_data.DashFunAccount, error) {
	values, err := url.ParseQuery(token)
	if err != nil {
		return nil, err
	}

	authDateStr := values.Get("auth_date")

	authDate, err := strconv.ParseInt(authDateStr, 10, 64)
	if err != nil {
		return nil, apperrors.ErrTokenInvalid
	}

	accId := values.Get("accountId")
	displayName := values.Get("display_name")
	Username := values.Get("username")

	data := map[string]string{
		"accountId":    accId,
		"username":     Username,
		"type":         values.Get("type"),
		"auth_date":    authDateStr,
		"display_name": displayName,
	}

	verified := tools.VerifySignedToken(data, conf.RC().TokenSecret, values.Get("hash"))
	if !verified {
		return nil, apperrors.ErrTokenInvalid
	}

	if time.Now().Unix()-authDate > 86400 {
		return nil, apperrors.ErrTokenExpired
	}

	//tg账号暂时本地不做保存，直接构造Account
	return &common_data.DashFunAccount{
		Id:          accId,
		Type:        common_data.DashFunAccountTypeTelegram,
		Username:    Username,
		Password:    "",
		Email:       "",
		CreateTime:  time.Now().UnixMilli(),
		Status:      common_data.DashFunAccountStatusNormal,
		DisplayName: displayName,
	}, nil
}

func (t *tgWebAccountProcessor) ResetPassword(username, newPassword string) error {
	return apperrors.ErrOperationNotSupported
}

func (t *tgWebAccountProcessor) IsSupportResetPassword() bool {
	return false
}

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
	acc, err := d.accountService.GetAccountById(accountId)
	if err != nil {
		return nil, err
	}

	values, err := url.ParseQuery(token)
	if err != nil {
		return nil, err
	}

	accId := values.Get("accountId")
	if accId != acc.Id {
		return nil, apperrors.ErrAccountNotFound
	}

	authDateStr := values.Get("auth_date")
	data := map[string]string{
		"accountId":    accId,
		"username":     values.Get("username"),
		"type":         values.Get("type"),
		"auth_date":    authDateStr,
		"display_name": values.Get("display_name"),
	}

	verified := tools.VerifySignedToken(data, conf.RC().TokenSecret, values.Get("hash"))
	if !verified {
		return nil, apperrors.ErrTokenInvalid
	}

	authDate, err := strconv.ParseInt(authDateStr, 10, 64)
	if err != nil {
		return nil, apperrors.ErrTokenInvalid
	}

	if time.Now().Unix()-authDate > 86400 {
		return nil, apperrors.ErrTokenExpired
	}

	return acc, nil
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

func GetProcessor(accountService *AccountService, accType common_data.DashFunAccountType) AccountProcessor {
	switch accType {
	case common_data.DashFunAccountTypeTelegram:
		return &tgWebAccountProcessor{accountService: accountService}
	case common_data.DashFunAccountTypeEmail:
		return &ducAccountProcessor{accountService: accountService}
	default:
		return &ducAccountProcessor{accountService: accountService}
	}
}
