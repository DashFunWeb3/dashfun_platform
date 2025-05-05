package firebase

import (
	"firebase_bot/internal/bot"
	"firebase_bot/internal/common"
	"firebase_bot/internal/conf"
	"firebase_bot/internal/data"
	"go.uber.org/zap"
	"math/rand"
	"time"
)

// UserActiveReportInterval 用户活跃报告间隔时间，在用户没有其他行为时，30秒上报一次
const UserActiveReportInterval = 30 * time.Second

type FirebaseUser struct {
	user                *data.User
	LatestReportTime    int64
	isNew               bool
	cfg                 *conf.AnalyticsConfig
	fa                  *Analytics
	currPage            *bot.PageViewSetting // 当前浏览的页面
	currPageStayTime    int                  // 当前页面停留时间
	currPageElapsedTime int                  // 当前页面已经经过的时间
}

func NewFirebaseUser(user *data.User, cfg *conf.AnalyticsConfig, isNew bool) *FirebaseUser {
	u := &FirebaseUser{
		user:             user,
		LatestReportTime: 0,
		isNew:            isNew,
		cfg:              cfg,
	}
	u.init()
	return u
}

func (fu *FirebaseUser) init() {
	u := fu.user

	fa, err := NewFirebaseAnalytics(fu.cfg, &AnalyticsOptions{
		UserId:          u.UserId,
		ClientID:        u.GetUID(),
		SessionID:       u.SessionId,
		SessionNumber:   u.SessionNo,
		UserLanguage:    u.Language,
		AppName:         fu.cfg.AppName,
		AppVersion:      fu.cfg.AppVersion,
		IsReturningUser: !fu.isNew,
		Origin:          "firebase",
		MaxCacheTime:    10,
		Debug:           fu.cfg.Debug,
		Headers: map[string]string{
			"User-Agent": u.ClientUA,
		},
		CustomArgs: nil,
		LogURL:     fu.cfg.LogUrl,
	})
	if err != nil {
		zap.S().Errorw("firebase init error", "error", err)
		return
	}
	fu.fa = fa
}

func (fu *FirebaseUser) LoginReport() {
	fa := fu.fa
	fa.LogEvent("page_view", common.M{"dl": "https://tma.dashfun.games/game-center", "dt": "DashFun", "method": "Telegram"})
	fa.LogEvent("user_login", common.M{})
}

// Active 活跃时间内报告
// elapsedTime: 上次调用到现在经过的时间，单位毫秒
func (fu *FirebaseUser) Active(elapsedTime int) {

	if fu.currPage == nil {
		fu.randomPageView()
	} else {
		fu.pageViewCycle(elapsedTime)
	}

	t := time.Now().UnixMilli() - fu.LatestReportTime
	if t > UserActiveReportInterval.Milliseconds() {
		fu.reportCurrentPage()
	}
}

func (fu *FirebaseUser) randomPageView() {
	// 随机选择一个页面
	exclude := ""
	if fu.currPage != nil {
		exclude = fu.currPage.Url
		fu.onLeavePage(fu.currPage)
	}
	p := bot.GetPageViewSettings().RandomPageView(exclude)

	fu.currPage = p

	sub := p.StayTime.Max - p.StayTime.Min
	sub = rand.Intn(sub)

	fu.currPageStayTime = (p.StayTime.Min + sub) * 1000
	fu.currPageElapsedTime = 0

	fu.reportCurrentPage()
	fu.onEnterPage(p)
}

func (fu *FirebaseUser) pageViewCycle(elapsedTime int) {
	fu.currPageElapsedTime += elapsedTime
	if fu.currPageElapsedTime >= fu.currPageStayTime {
		fu.randomPageView()
	}
}

func (fu *FirebaseUser) onLeavePage(page *bot.PageViewSetting) {
	if page.EventsOnLeave != nil {
		for _, e := range page.EventsOnLeave {
			if e.Rate > 0 && rand.Intn(100) < e.Rate {
				fu.fa.LogEvent(e.Name, e.Params)
			}
		}
	}
}

func (fu *FirebaseUser) onEnterPage(page *bot.PageViewSetting) {
	if page.EventsOnEnter != nil {
		for _, e := range page.EventsOnEnter {
			if e.Rate > 0 && rand.Intn(100) < e.Rate {
				fu.fa.LogEvent(e.Name, e.Params)
			}
		}
	}
}

func (fu *FirebaseUser) PaymentReport(itemId, itemTitle, category, brand, txId string, price int) {

	item := &common.M{
		"id":       itemId,
		"name":     itemTitle,
		"category": category,
		"brand":    brand,
		"price":    price, //fmt.Sprintf("%.2f", float64(price)/100),
	}
	items := make([]common.M, 1)
	items[0] = *item
	params := &common.M{
		"cu":             "USD",
		"value":          price, //fmt.Sprintf("%.2f", float64(price)/100),
		"transaction_id": txId,
		"items":          items,
		"dl":             bot.GetPageUrl("/game-center/recharge"),
		"dt":             "DashFun",
		"method":         "Telegram",
	}

	fu.fa.LogEvent("purchase", *params)
}

func (fu *FirebaseUser) reportCurrentPage() {
	t := time.Now().UnixMilli() - fu.LatestReportTime
	p := fu.currPage
	//上报当前页
	fu.fa.LogEvent("page_view", common.M{"dl": bot.GetPageUrl(p.Url), "dt": p.Title, "method": "Telegram"})
	fu.fa.LogEvent("user_engagement", common.M{"engagement_time_msec": t})

	fu.updateReportTime()
}

func (fu *FirebaseUser) updateReportTime() {
	fu.LatestReportTime = time.Now().UnixMilli()
}
