package data

import (
	"firebase_bot/internal/bot"
	"firebase_bot/internal/conf"
	"fmt"
	"go.uber.org/zap"
	"time"
)

type UserStatus int32

const (
	Offline UserStatus = iota
	Online
	Waiting
)

type User struct {
	UserId        string               `bson:"user_id"`         //用户id
	ClientId      string               `bson:"client_id"`       //用户cid
	SessionId     string               `bson:"session_id"`      //用户sid
	BatchId       string               `bson:"batch_id"`        //用户批次id，用于区分不同的用户批次
	SessionNo     int                  `bson:"session_no"`      //用户session序号, 每次+1
	Language      string               `bson:"language"`        //用户语言
	CreateTime    int64                `bson:"create_time"`     //创建时间
	ClientUA      string               `bson:"client_ua"`       //用户的UA
	Behaviour     []*bot.UserBehaviour `bson:"behaviour"`       //行为
	OnlineTime    int64                `bson:"online_time"`     //在线时长
	LastLoginTime int64                `bson:"last_login_time"` //最后登录时间
	NextLoginTime int64                `bson:"next_login_time"` //下次登录时间
	LoginCount    int                  `bson:"login_count"`     //登录次数
	ActiveDays    int                  `bson:"active_days"`     //活跃天数
	Status        UserStatus           `bson:"status"`          //用户状态
	PayRecord     map[int]bool         `bson:"pay_record"`      //支付记录，指定天数是否已经完成支付
	//deprecated
	BehaviourId int `bson:"behaviour_id"` //行为id
}

func (u *User) GetUID() string {
	return fmt.Sprintf("%s.%s", u.ClientId, u.SessionId)
}

func (u *User) IsOnline() bool {
	return u.Status == Online
}

func (u *User) IsActivating(runningDays int) bool {
	behaviour := u.Behaviour[len(u.Behaviour)-1]
	days := behaviour.ActiveSetting.Days
	//最后一次登录日在runningDays之前了，用户已经不活跃了
	if days < runningDays && u.Status == Offline {
		return false
	}
	return true
}

// deprecated
func (u *User) IsActivatingOld() bool {
	behaviour := u.GetBehaviour()
	days := behaviour.ActiveSetting.Days
	if days != -1 && u.ActiveDays >= days && u.Status == Offline {
		return false
	}
	return true
}

func (u *User) OnLogin(onlineTime int64) {
	currentDate := conf.LC().BotConfig.NowTime().Day()
	lastLoginDate := conf.LC().BotConfig.ToTime(u.LastLoginTime).Day()

	if lastLoginDate != currentDate {
		u.LoginCount = 0
		u.ActiveDays++
	}
	u.NextLoginTime = 0
	u.LastLoginTime = time.Now().UTC().UnixMilli()
	u.LoginCount++
	u.SessionNo++
	u.OnlineTime = onlineTime
	u.Status = Online
	zap.S().Infof("用户%s[SessionNo:%d]登录，已活跃[%d/%d]天，本次在线%d秒", u.GetUID(), u.SessionNo, u.ActiveDays, len(u.Behaviour), u.OnlineTime/1000)
}

func (u *User) OnPay(day int, amount int) {
	if !u.IsPaid(day) {
		u.SetPaid(day)
		zap.S().Infof("用户%s[SessionNo:%d]于在第%d天支付了%.2f元", u.GetUID(), u.SessionNo, day, float64(amount)/100.0)
	}
}

func (u *User) OnLogoff() {
	u.OnlineTime = 0
	u.Status = Offline
	zap.S().Infof("用户%s登出", u.GetUID())
}

// deprecated
func (u *User) GetBehaviour() *bot.UserBehaviour {
	return bot.GetBehaviour(u.BehaviourId)
}

func (u *User) GetUserBehaviour(runningDays int) *bot.UserBehaviour {
	var ret *bot.UserBehaviour
	if len(u.Behaviour) == 0 {
		ret = nil
	}

	for _, b := range u.Behaviour {
		if b.ActiveSetting.Days == runningDays {
			ret = b
			break
		}
	}

	if ret == nil {
		//行为为空，使用默认行为
		zap.S().Errorw("lget user behaviour failed", "user", u.UserId, "refreshDays", runningDays, "error", "behaviour is nil")
		ret = &bot.UserBehaviour{
			OnlineTimeSetting: bot.OnlineTimeSetting{
				Min: 1,
				Max: 30,
			},
			ActiveSetting: bot.ActiveSetting{
				Days:               runningDays,
				Login:              1,
				ActiveTimePerLogin: 0,
			},
		}
	}

	return ret
}

func (u *User) IsPaid(day int) bool {
	if u.PayRecord == nil {
		return false
	}
	if _, ok := u.PayRecord[day]; ok {
		return true
	}
	return false
}

func (u *User) SetPaid(day int) {
	if u.PayRecord == nil {
		u.PayRecord = make(map[int]bool)
	}
	u.PayRecord[day] = true
}
