package bot

import (
	"math/rand"
)

type OnlineTimeSetting struct {
	Max int `json:"max" bson:"max"`
	Min int `json:"min" bson:"min"`
}

type ActiveSetting struct {
	Days               int `json:"days" bson:"days"`                                //登录日，刷新第几日登陆
	Login              int `json:"login" bson:"login"`                              //每日登录次数，目前没用
	ActiveTimePerLogin int `json:"active_time_per_login" bson:"activeTimePerLogin"` //每次登陆的最大活跃时长,如果剩余登录次数==1，则会忽略这个值，耗尽所有在线时长, 没用了
	PayAmount          int `json:"pay_amount" bson:"payAmount"`                     //付费金额，单位分，>0则用户会在这天登录时进行付费
}

type UserBehaviour struct {
	Weight            int               `json:"weight" bson:"weight"`                         //没用了
	OnlineTimeSetting OnlineTimeSetting `json:"online_time_setting" bson:"onlineTimeSetting"` //在线时长设置，单位分钟，创建用户后随机一个数值
	ActiveSetting     ActiveSetting     `json:"active_setting" bson:"activeSetting"`
}

var userBehaviours = []UserBehaviour{
	//此类用户当日流失，在线时长1分钟-2小时不等
	{
		Weight:            35,
		OnlineTimeSetting: OnlineTimeSetting{Max: 120, Min: 1},
		ActiveSetting: ActiveSetting{
			Days:               1,
			Login:              1,
			ActiveTimePerLogin: 30,
		},
	},
	//此类用户第二日流失，在线时长10分钟-3小时
	{
		Weight:            55,
		OnlineTimeSetting: OnlineTimeSetting{Max: 180, Min: 10},
		ActiveSetting: ActiveSetting{
			Days:               2,
			Login:              3,
			ActiveTimePerLogin: 30,
		},
	},
	//此类用户第三日流失，在线时长10分钟-4小时
	{
		Weight:            10,
		OnlineTimeSetting: OnlineTimeSetting{Max: 240, Min: 10},
		ActiveSetting: ActiveSetting{
			Days:               3,
			Login:              4,
			ActiveTimePerLogin: 30,
		},
	},
}

var totalWeight = -1

func getWeightTotal() int {
	if totalWeight == -1 {
		totalWeight = 0
		for _, b := range userBehaviours {
			totalWeight += b.Weight
		}
	}
	return totalWeight
}

func RandomBehaviour() (int, *UserBehaviour) {
	total := getWeightTotal()
	v := rand.Intn(total)

	p := 0
	index := 0
	for index = 0; index < len(userBehaviours); index++ {
		ub := userBehaviours[index]
		p += ub.Weight
		if p >= v {
			break
		}
	}
	return index, GetBehaviour(index)
}

func GetBehaviour(index int) *UserBehaviour {
	if index < 0 {
		index = 0
	} else if index >= len(userBehaviours) {
		index = len(userBehaviours) - 1
	}
	return &userBehaviours[index]
}
