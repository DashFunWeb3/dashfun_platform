package channel_processor

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common_data"
	"github.com/dashfun_web3/usercenter/internal/conf"
	"github.com/dashfun_web3/usercenter/internal/data"
	"net/url"
	"time"
)

type DUCChannelInfo struct {
	accId       string
	from        common_data.DashFunUserFrom
	displayName string
	username    string
	authData    string
}

func (d *DUCChannelInfo) GetFrom() common_data.DashFunUserFrom {
	return d.from
}

func (d *DUCChannelInfo) GetChannelId() string {
	return d.accId
}

func (d *DUCChannelInfo) GetDisplayName() string {
	return d.displayName
}

func (d *DUCChannelInfo) GetUsername() string {
	return d.username
}

func (d *DUCChannelInfo) GetAvatar() []byte {
	return make([]byte, 0)
}

func (d *DUCChannelInfo) GetAuthData() string {
	return d.authData
}

type authUserData struct {
	AccId       string `json:"acc_id"`
	Username    string `json:"username"`
	AccType     string `json:"type"`
	DisplayName string `json:"display_name"`
}

type DUCChannelProcessor struct {
}

func (d *DUCChannelProcessor) Process(authData string, expIn time.Duration) (data.ChannelInfo, error) {
	secret := conf.RC().TokenSecret
	// Parse authData as URL query string
	values, err := url.ParseQuery(authData)
	if err != nil {
		return nil, err
	}
	authDate := values.Get("auth_date")
	hash := values.Get("hash")

	user := values.Get("user")
	userData := authUserData{}

	err = json.Unmarshal([]byte(user), &userData)
	if err != nil {
		return nil, err
	}

	data := map[string]string{
		"accountId":    userData.AccId,
		"username":     userData.Username,
		"type":         userData.AccType,
		"auth_date":    authDate,
		"display_name": userData.DisplayName,
	}

	hash1 := tools.GenerateSignedToken(data, secret)

	if hash != hash1 {
		return nil, errors.New(fmt.Sprintf("signature error"))
	}

	info := DUCChannelInfo{
		accId:       userData.AccId,
		from:        common_data.DF_UserFrom_UserCenter,
		displayName: userData.DisplayName,
		username:    userData.Username,
		authData:    authData,
	}

	return &info, nil
}
