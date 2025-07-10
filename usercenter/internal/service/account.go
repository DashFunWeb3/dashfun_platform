package service

import (
	"fmt"
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common/snowflake"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common_data"
	"github.com/dashfun_web3/usercenter/internal/conf"
	"github.com/dashfun_web3/usercenter/internal/repo"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type AccountService struct {
	idGen              *snowflake.Worker
	accountRepo        repo.AccountRepo
	verifyCodeService  *VerifyCodeService
	pinPointService    *PinPointService
	requestCache       *tools.GenericCache[*VerifyCodeData]
	resetPasswordCache *tools.GenericCache[*common_data.ResetPasswordRequest]
}

func NewAccountService(accountRepo repo.AccountRepo, verifyCodeService *VerifyCodeService, pinPointService *PinPointService) *AccountService {
	s := &AccountService{
		idGen:              snowflake.Must(snowflake.GetWorker(common_data.WorkerAccountId)),
		accountRepo:        accountRepo,
		verifyCodeService:  verifyCodeService,
		pinPointService:    pinPointService,
		requestCache:       tools.NewCache[*VerifyCodeData](time.Minute * 1),
		resetPasswordCache: tools.NewCache[*common_data.ResetPasswordRequest](time.Minute * 5),
	}
	return s
}

func (s *AccountService) newAccountId() string {
	id := s.idGen.NextId()
	return "AC" + strconv.FormatInt(id, 36)
}

func (s *AccountService) CreateEmailAccount(username, password string) (*common_data.DashFunAccount, error) {
	existed, _ := s.accountRepo.GetAccountByName(username)
	if existed != nil {
		return nil, apperrors.ErrAccountAlreadyExists
	}

	account := &common_data.DashFunAccount{
		//Id:          s.newAccountId(),
		Type:        common_data.DashFunAccountTypeEmail,
		Username:    username,
		Password:    password,
		Email:       username,
		DisplayName: username,
		CreateTime:  time.Now().UnixMilli(),
		Status:      common_data.DashFunAccountStatusUnvalidated,
	}

	account, err := s.CreateAccount(account)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (s *AccountService) CreateAccount(acc *common_data.DashFunAccount) (*common_data.DashFunAccount, error) {
	acc.Id = s.newAccountId()
	if strings.TrimSpace(acc.DisplayName) == "" {
		// If display name is still empty, use the username as display name
		acc.DisplayName = acc.Id
	}
	account, err := s.accountRepo.SaveOrUpdate(acc)
	if err != nil {
		return nil, err
	}

	return account, nil
}
func (s *AccountService) DeleteAccount(accountId string) error {
	acc, err := s.accountRepo.GetAccountById(accountId)
	if err != nil {
		return err
	}
	if acc == nil {
		return apperrors.ErrAccountNotFound
	}

	acc.Status = common_data.DashFunAccountStatusDeleted
	acc.Username = "DELETED" + acc.Id
	_, err = s.accountRepo.SaveOrUpdate(acc)
	if err != nil {
		return err
	}
	return nil
}

func (s *AccountService) GetAccountById(accountId string) (*common_data.DashFunAccount, error) {
	acc, err := s.accountRepo.GetAccountById(accountId)
	if err != nil {
		return nil, err
	}
	if acc == nil {
		return nil, apperrors.ErrAccountNotFound
	} else {
		return acc, nil
	}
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

func (s *AccountService) UpdateAccount(acc *common_data.DashFunAccount) (*common_data.DashFunAccount, error) {
	return s.accountRepo.SaveOrUpdate(acc)
}

func (s *AccountService) AccountLogin(username, password string, accType common_data.DashFunAccountType) (*common_data.DashFunAccount, error) {
	processor := GetProcessor(s, accType)
	acc, err := processor.ProcessAccount(username, password)
	if err != nil {
		return acc, err
	}
	if acc.Status != common_data.DashFunAccountStatusNormal {
		return nil, apperrors.ErrAccountNotFound
	}
	return acc, nil
}

func (s *AccountService) VerifyAccountToken(accountId, token string) (*common_data.DashFunAccount, error) {
	acc, err := s.GetAccountById(accountId)
	if err != nil {
		return nil, err
	}

	if acc.Status != common_data.DashFunAccountStatusNormal {
		return nil, apperrors.ErrAccountNotFound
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
		// 暂时不考虑超时问题
		//return nil, apperrors.ErrTokenExpired
	}

	return acc, nil
}

func (s *AccountService) MakeAccountToken(account *common_data.DashFunAccount) string {
	data := map[string]string{
		"accountId":    account.Id,
		"username":     account.Username,
		"type":         strconv.Itoa(int(account.Type)),
		"auth_date":    fmt.Sprintf("%d", time.Now().Unix()),
		"display_name": account.DisplayName,
	}
	secret := tools.GenerateSignedToken(data, conf.RC().TokenSecret)
	data["hash"] = secret

	queryString := ""
	for k, v := range data {
		if len(queryString) > 0 {
			queryString += "&"
		}
		queryString += fmt.Sprintf("%s=%s", k, v)
	}
	return queryString
}

func (s *AccountService) RequestSendVerifyEmailById(accountId string) (string, error) {
	acc, err := s.accountRepo.GetAccountById(accountId)
	if err != nil {
		return "", err
	}
	return s.requestSendVerifyEmail(acc)
}

func (s *AccountService) RequestSendVerifyEmail(username string) (string, error) {
	acc, err := s.accountRepo.GetAccountByName(username)
	if err != nil {
		return "", err
	}

	return s.requestSendVerifyEmail(acc)
}

func (s *AccountService) requestSendVerifyEmail(acc *common_data.DashFunAccount) (string, error) {

	token := getVerifyCodeToken(acc.Id)

	if _, existed := s.requestCache.Get(token); existed {
		return "", apperrors.ErrVerifyCodeTooManyRequests
	}

	code := s.verifyCodeService.RequestVerifyCode(token)

	err := s.pinPointService.SendVerifyCode(acc.Email, code.Code)
	if err != nil {
		return "", err
	}

	s.requestCache.Set(token, code)

	return code.Code, nil
}

func (s *AccountService) VerifyEmailCode(username, code string) (*common_data.DashFunAccount, error) {
	acc, err := s.accountRepo.GetAccountByName(username)
	if err != nil {
		return nil, err
	}

	err = s.verifyEmailCode(acc, code)
	if err != nil {
		return nil, err
	} else {
		return acc, nil
	}
}

func (s *AccountService) VerifyEmailCodeById(accountId, code string) (*common_data.DashFunAccount, error) {
	acc, err := s.accountRepo.GetAccountById(accountId)
	if err != nil {
		return nil, err
	}
	err = s.verifyEmailCode(acc, code)
	if err != nil {
		return nil, err
	} else {
		return acc, nil
	}
}

func (s *AccountService) verifyEmailCode(acc *common_data.DashFunAccount, code string) error {
	token := getVerifyCodeToken(acc.Id)

	validate, err := s.verifyCodeService.VerifyCode(token, code)
	if err != nil {
		return err
	}

	if !validate {
		return apperrors.ErrVerifyCodeInvalid
	}

	acc.Status = common_data.DashFunAccountStatusNormal

	s.accountRepo.SaveOrUpdate(acc)

	return nil
}

func (s *AccountService) CheckToken(accountId, token string, accType common_data.DashFunAccountType) (*common_data.DashFunAccount, error) {
	processor := GetProcessor(s, accType)
	acc, err := processor.CheckToken(accountId, token)
	if err != nil {
		return nil, err
	}
	return acc, nil
}

func (s *AccountService) RequestResetPassword(username string, accType common_data.DashFunAccountType) (*common_data.ResetPasswordRequest, error) {
	processor := GetProcessor(s, accType)
	if !processor.IsSupportResetPassword() {
		return nil, apperrors.ErrOperationNotSupported
	}

	acc, err := s.accountRepo.GetAccountByName(username)
	if err != nil {
		return nil, err
	}

	if acc.Email == "" {
		return nil, apperrors.ErrAccountNotFound
	}

	key := getResetPasswordToken(username)

	v := s.verifyCodeService.RequestVerifyCode(key)
	req := &common_data.ResetPasswordRequest{
		Username: username,
		Token:    v.Token,
	}
	s.resetPasswordCache.Set(v.Token, req)
	s.pinPointService.SendResetPasswordCode(acc.Email, v.Code)
	return req, nil
}

func (s *AccountService) ResetPassword(username, code, newPassword string, accType common_data.DashFunAccountType) error {
	processor := GetProcessor(s, accType)
	if !processor.IsSupportResetPassword() {
		return apperrors.ErrOperationNotSupported
	}

	key := getResetPasswordToken(username)

	_, exist := s.resetPasswordCache.Get(key)
	if !exist {
		return apperrors.ErrVerifyCodeExpired
	}

	verifyCode, err := s.verifyCodeService.VerifyCode(key, code)
	if err != nil {
		return err
	}

	if !verifyCode {
		return apperrors.ErrVerifyCodeInvalid
	}

	err = processor.ResetPassword(username, newPassword)
	if err != nil {
		return err
	}
	return nil
}

func getVerifyCodeToken(accId string) string {
	return fmt.Sprintf("vc-%s", accId)
}

func getResetPasswordToken(key string) string {
	return fmt.Sprintf("rp-%s", key)
}
