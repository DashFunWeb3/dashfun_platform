package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common_data"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"net/http"
	"slices"
	"strings"
	"time"
)

type appleAccount struct {
	User     string `json:"user"`
	Email    string `json:"email"`
	FullName struct {
		NamePrefix interface{} `json:"namePrefix"`
		GivenName  string      `json:"givenName"`
		NameSuffix interface{} `json:"nameSuffix"`
		MiddleName interface{} `json:"middleName"`
		FamilyName string      `json:"familyName"`
		Nickname   interface{} `json:"nickname"`
	} `json:"fullName"`
	IdentityToken     string `json:"identityToken"`
	AuthorizationCode string `json:"authorizationCode"`
}

type appleAccountProcessor struct {
	accountService *AccountService
}

func (a appleAccountProcessor) ProcessAccount(username, password string) (*common_data.DashFunAccount, error) {
	appleAcc := &appleAccount{}
	unmarshalErr := json.Unmarshal([]byte(password), appleAcc)
	if unmarshalErr != nil {
		return nil, apperrors.ErrTokenInvalid
	}

	token, err := VerifyAppleToken(appleAcc.IdentityToken, "com.dashfun.app")
	if err != nil {
		return nil, fmt.Errorf("failed to verify apple token: %w", err)
	}

	appleUID := token.Subject()

	dashFunAcc, err := a.accountService.GetAccountByName(appleUID)
	if err != nil && !errors.Is(err, apperrors.ErrAccountNotFound) {
		return nil, err
	}

	pc := token.PrivateClaims()

	if errors.Is(err, apperrors.ErrAccountNotFound) {
		//create new account
		dashFunAcc = &common_data.DashFunAccount{
			Type:        common_data.DashFunAccountTypeAppleId,
			Username:    appleUID,
			Password:    appleAcc.IdentityToken, // Store the identity token as password
			Email:       appleAcc.Email,
			CreateTime:  time.Now().UnixMilli(),
			Status:      common_data.DashFunAccountStatusNormal,
			DisplayName: appleAcc.FullName.GivenName + " " + appleAcc.FullName.FamilyName,
		}

		if dashFunAcc.Email == "" {
			// If email is not provided, set a default email
			email, _ := pc["email"].(string)
			if email != "" {
				dashFunAcc.Email = email
			}
		}

		if strings.TrimSpace(dashFunAcc.DisplayName) == "" {
			dashFunAcc.DisplayName = dashFunAcc.Email
		}

		_, err = a.accountService.CreateAccount(dashFunAcc)
		if err != nil {
			return nil, err
		}
	}

	return dashFunAcc, nil
}

func (a appleAccountProcessor) CheckToken(accountId, token string) (*common_data.DashFunAccount, error) {
	return a.accountService.VerifyAccountToken(accountId, token)
}

func (a appleAccountProcessor) IsSupportResetPassword() bool {
	return false
}

func (a appleAccountProcessor) ResetPassword(username, newPassword string) error {
	return apperrors.ErrOperationNotSupported
}

func VerifyAppleToken(tokenString string, clientID string) (jwt.Token, error) {
	// 1. 获取 Apple 的 JWK 公钥
	set, err := jwk.Fetch(context.Background(), "https://appleid.apple.com/auth/keys",
		jwk.WithHTTPClient(http.DefaultClient),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch jwk: %w", err)
	}

	// 2. 解析并验证 token（自动用 kid 匹配对应公钥）
	token, err := jwt.Parse([]byte(tokenString), jwt.WithKeySet(set), jwt.WithValidate(true))
	if err != nil {
		return nil, fmt.Errorf("failed to verify token: %w", err)
	}

	// 3. 校验 iss、aud 等字段
	if token.Issuer() != "https://appleid.apple.com" {
		return nil, fmt.Errorf("invalid issuer")
	}

	if !slices.Contains(token.Audience(), clientID) {
		return nil, fmt.Errorf("invalid audience")
	}

	return token, nil
}
