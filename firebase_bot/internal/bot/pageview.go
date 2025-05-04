package bot

import (
	"firebase_bot/internal/common"
	"fmt"
	"math/rand"
)

const UrlRoot = "https://tma.dashfun.games" //页面地址前缀
type StayTime struct {
	Min int `json:"min"` //最小停留时间，单位秒
	Max int `json:"max"` //最大停留时间，单位秒
}

type EventSetting struct {
	Name   string   `json:"name"`   //事件名称
	Rate   int      `json:"rate"`   //事件触发概率，0-100
	Params common.M `json:"params"` //事件参数
}

type PageViewSettings struct {
	Settings []PageViewSetting `json:"settings"` //页面设置
}

type PageViewSetting struct {
	Weight        int            `json:"weight"`          //页面权重
	Url           string         `json:"url"`             //页面地址
	Title         string         `json:"title"`           //页面标题
	StayTime      StayTime       `json:"stay_time"`       //页面停留时间设置
	EventsOnEnter []EventSetting `json:"events_on_enter"` //页面进入时触发的事件
	EventsOnLeave []EventSetting `json:"events_on_leave"` //页面离开时触发的事件
}

// 用户在每个页面的停留时间，以及页面权重
// 事件不用设置page_view，用户进入页面时会自动触发page_view事件
var userPageViewSetting []PageViewSetting
var userPageViewSettings *PageViewSettings

func GetPageViewSettings() *PageViewSettings {
	if userPageViewSettings == nil {
		userPageViewSetting = []PageViewSetting{
			{
				Weight: 50,
				Url:    "/game-center/game",
				Title:  "DashFun",
				StayTime: StayTime{
					Min: 30,
					Max: 1200,
				},
				EventsOnEnter: []EventSetting{
					{
						Name:   "Game_Loaded",
						Rate:   100,
						Params: common.M{},
					}, {
						Name:   "Game_Enter",
						Rate:   100,
						Params: common.M{},
					},
				},
				EventsOnLeave: []EventSetting{
					{
						Name:   "Game_Unload",
						Rate:   30,
						Params: common.M{},
					},
				},
			},
			{
				Weight: 40,
				Url:    "/game-center/main",
				Title:  "DashFun",
				StayTime: StayTime{
					Min: 50,
					Max: 120,
				},
				EventsOnEnter: []EventSetting{
					{
						Name:   "page_view",
						Rate:   100,
						Params: common.M{"dl": GetPageUrl("/game-center"), "dt": "DashFun", "method": "Telegram"},
					},
				},
				EventsOnLeave: nil,
			},
			{
				Weight: 10,
				Url:    "/game-center/tasks",
				Title:  "DashFun",
				StayTime: StayTime{
					Min: 50,
					Max: 120,
				},
				EventsOnEnter: []EventSetting{
					{
						Name:   "page_view",
						Rate:   100,
						Params: common.M{"dl": GetPageUrl("/game-center"), "dt": "DashFun", "method": "Telegram"},
					},
				},
				EventsOnLeave: nil,
			},
			{
				Weight: 5,
				Url:    "/game-center/friends",
				Title:  "DashFun",
				StayTime: StayTime{
					Min: 30,
					Max: 70,
				},
				EventsOnEnter: []EventSetting{
					{
						Name:   "page_view",
						Rate:   100,
						Params: common.M{"dl": GetPageUrl("/game-center"), "dt": "DashFun", "method": "Telegram"},
					},
				},
				EventsOnLeave: nil,
			},
			{
				Weight: 20,
				Url:    "/game-center/games",
				Title:  "DashFun",
				StayTime: StayTime{
					Min: 60,
					Max: 120,
				},
				EventsOnEnter: []EventSetting{
					{
						Name:   "page_view",
						Rate:   100,
						Params: common.M{"dl": GetPageUrl("/game-center"), "dt": "DashFun", "method": "Telegram"},
					},
				},
				EventsOnLeave: nil,
			},
			{
				Weight: 10,
				Url:    "/game-center/spin",
				Title:  "DashFun",
				StayTime: StayTime{
					Min: 60,
					Max: 120,
				},
				EventsOnEnter: []EventSetting{
					{
						Name:   "page_view",
						Rate:   100,
						Params: common.M{"dl": GetPageUrl("/game-center"), "dt": "DashFun", "method": "Telegram"},
					},
				},
				EventsOnLeave: nil,
			},
			{
				Weight: 5,
				Url:    "/game-center/tops",
				Title:  "DashFun",
				StayTime: StayTime{
					Min: 60,
					Max: 120,
				},
				EventsOnEnter: []EventSetting{
					{
						Name:   "page_view",
						Rate:   100,
						Params: common.M{"dl": GetPageUrl("/game-center"), "dt": "DashFun", "method": "Telegram"},
					},
				},
				EventsOnLeave: nil,
			},
			{
				Weight: 3,
				Url:    "/game-center/profile",
				Title:  "DashFun",
				StayTime: StayTime{
					Min: 10,
					Max: 30,
				},
				EventsOnEnter: []EventSetting{
					{
						Name:   "page_view",
						Rate:   100,
						Params: common.M{"dl": GetPageUrl("/game-center"), "dt": "DashFun", "method": "Telegram"},
					},
				},
				EventsOnLeave: nil,
			},
			{
				Weight: 5,
				Url:    "/game-center/recharge",
				Title:  "DashFun",
				StayTime: StayTime{
					Min: 30,
					Max: 230,
				},
				EventsOnEnter: []EventSetting{
					{
						Name:   "page_view",
						Rate:   100,
						Params: common.M{"dl": GetPageUrl("/game-center"), "dt": "DashFun", "method": "Telegram"},
					},
				},
				EventsOnLeave: nil,
			},
		}
		userPageViewSettings = &PageViewSettings{
			Settings: userPageViewSetting,
		}
	}
	return userPageViewSettings
}

func GetPageUrl(page string) string {
	return fmt.Sprintf("%s%s", UrlRoot, page)
}

func (p *PageViewSettings) RandomPageView(excludePath string) *PageViewSetting {
	total := 0
	for _, s := range p.Settings {
		if s.Url != excludePath {
			total += s.Weight
		}
	}
	v := rand.Intn(total)

	pv := 0
	index := 0
	for index = 0; index < len(p.Settings); index++ {
		pvs := p.Settings[index]
		if pvs.Url == excludePath {
			continue
		}
		pv += pvs.Weight
		if pv >= v {
			break
		}
	}
	return &p.Settings[index]
}
