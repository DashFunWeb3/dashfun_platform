package events

import (
	"github.com/dashfun_web3/common/events"
	"github.com/dashfun_web3/common_data"
	"github.com/dashfun_web3/usercenter/internal/data"
)

type EventUserEnterGame struct {
	User *common_data.DashFunUser
	Game *common_data.DashFunGame
}

type UserReferrerEvent struct {
	User        *common_data.DashFunUser //用户
	Referrer    *common_data.DashFunUser //推荐人
	IsNewCreate bool                     //是否是新创建用户
}

var UserLoginEvents = events.NewEvent[*data.UserSession]()
var UserReferrerEvents = events.NewEvent[*UserReferrerEvent]()
