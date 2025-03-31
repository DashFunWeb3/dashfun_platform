package channel_processor

import (
	"fmt"
	"github.com/dashfun_web3/common_data"
	"github.com/dashfun_web3/usercenter/internal/conf"
	"github.com/dashfun_web3/usercenter/internal/data"
	"github.com/dashfun_web3/usercenter/internal/third_part/telegram"
	initdata "github.com/telegram-mini-apps/init-data-golang"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type TGChannelInfo struct {
	tgId        string
	from        common_data.DashFunUserFrom
	displayName string
	username    string
	authData    string
}

func (t *TGChannelInfo) GetFrom() common_data.DashFunUserFrom {
	return t.from
}

func (t *TGChannelInfo) GetChannelId() string {
	return t.tgId
}

func (t *TGChannelInfo) GetDisplayName() string {
	return t.displayName
}

func (t *TGChannelInfo) GetUsername() string {
	return t.username
}

func (t *TGChannelInfo) GetAuthData() string {
	return t.authData
}

func (t *TGChannelInfo) GetAvatar() []byte {
	tgId, err := strconv.ParseInt(t.GetChannelId(), 10, 64)
	if err != nil {
		return nil
	}
	photoUrl := telegram.Get().GetUserPhotoUrl(tgId)
	if photoUrl == "" {
		return nil
	}

	resp, err := http.Get(photoUrl)
	if err == nil {
		defer resp.Body.Close()
		d, err := io.ReadAll(resp.Body)
		if err == nil {
			return d
		}
		return nil
	}
	return nil
}

type TGChannelProcessor struct {
}

func (t *TGChannelProcessor) Process(authData string, expIn time.Duration) (data.ChannelInfo, error) {
	token := conf.RC().TelegramCfg.Token
	testIdx := strings.LastIndex(token, "/test")
	if testIdx >= 0 {
		token = token[:testIdx]
	}
	initData, err := initdata.Parse(authData)
	if err != nil {
		return nil, err
	}

	tgUser := initData.User

	info := &TGChannelInfo{
		tgId:        fmt.Sprintf("%d", tgUser.ID),
		from:        common_data.DF_UserFrom_TG,
		displayName: fmt.Sprintf("%s %s", tgUser.FirstName, tgUser.LastName),
		username:    tgUser.Username,
		authData:    authData,
	}

	if !conf.LC().EnvCfg.IsProd() {
		//非生产环境下，如果FirstName==Test并且id以999开头，则不验证，且做为测试账户登录
		if initData.User.FirstName == "Test" && strings.HasPrefix(strconv.Itoa(int(initData.User.ID)), "999") {
			return info, nil
		}
	}

	err = initdata.Validate(authData, token, expIn)
	if err != nil {
		return nil, err
	}

	return info, nil
}
