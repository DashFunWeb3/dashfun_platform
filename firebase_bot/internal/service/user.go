package service

import (
	"firebase_bot/internal/bot"
	"firebase_bot/internal/conf"
	"firebase_bot/internal/data"
	"firebase_bot/internal/repo"
	"firebase_bot/internal/utils"
	"fmt"
	"github.com/dashfun_web3/common/snowflake"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common/tools/collections"
	"github.com/dashfun_web3/common_data"
	"go.uber.org/zap"
	"log"
	"math/rand"
	"sort"
	"strconv"
	"time"
)

// UserService 用户服务
// 负责用户的生命周期，创建、活动等
// 持久化用户数据
type UserService struct {
	scheduler     *tools.Scheduler
	userList      collections.List[*data.User]
	userRepo      repo.UserRepo
	uaMgr         *bot.UAMgr
	idGen         *snowflake.Worker
	retention     map[int]float64 //留存率，key:天数，value:留存率
	recordService *RecordService
}

func NewUserService(scheduler *tools.Scheduler, userRepo repo.UserRepo, uaMgr *bot.UAMgr, recordService *RecordService) *UserService {
	us := &UserService{
		scheduler:     scheduler,
		userRepo:      userRepo,
		recordService: recordService,
		uaMgr:         uaMgr,
	}
	us.init()
	return us
}

// fillRetention 填充留存率，90天的
func (u *UserService) fillRetention() {
	cfg := conf.LC().BotConfig
	retention := make(map[int]float64)
	retention[1] = 100
	for i := 2; i <= 8; i++ {
		retention[i] = utils.Lerp(float64(cfg.Retention[0]), float64(cfg.Retention[1]), float64(i-2)/6, 2)
	}
	for i := 9; i <= 30; i++ {
		retention[i] = utils.Lerp(float64(cfg.Retention[1]), float64(cfg.Retention[2]), float64(i-8)/22, 2)
	}
	for i := 31; i <= 90; i++ {
		retention[i] = utils.Lerp(float64(cfg.Retention[2]), float64(cfg.Retention[3]), float64(i-30)/60, 2)
	}
	u.retention = retention
}

//
//func simulateUserRetention() {
//	count := make(map[int]int)
//	cfg := conf.LC().BotConfig
//	retention := make(map[int]float64)
//	retention[1] = 100
//	for i := 2; i <= 7; i++ {
//		retention[i] = utils.Lerp(float64(cfg.Retention[0]), float64(cfg.Retention[1]), float64(i-2)/5, 2)
//	}
//	for i := 8; i <= 30; i++ {
//		retention[i] = utils.Lerp(float64(cfg.Retention[1]), float64(cfg.Retention[2]), float64(i-7)/23, 2)
//	}
//	for i := 31; i <= 90; i++ {
//		retention[i] = utils.Lerp(float64(cfg.Retention[2]), float64(cfg.Retention[3]), float64(i-30)/60, 2)
//	}
//
//	//模拟10万个用户
//	for i := 0; i < 100000; i++ {
//		for d := 1; d <= 90; d++ {
//			if d == 1 {
//				count[d]++
//			} else {
//				r := retention[d]
//				v := rand.Float64() * 100
//				if v < r {
//					count[d]++
//				}
//			}
//		}
//	}
//
//	for d := 1; d <= 90; d++ {
//		fmt.Printf("第%d天留存率: %.2f%%\t登录用户数: %d\n", d, retention[d], count[d])
//	}
//}

func (u *UserService) init() {
	u.fillRetention()

	data.UserRefreshEvents.On(u.onUserRefreshed)
	u.idGen = snowflake.Must(snowflake.GetWorker(common_data.WorkerUserId))

	cfg := conf.LC().BotConfig

	u.userList = collections.NewSynchronizedList[*data.User]()
	//load all users from db
	if u.userRepo != nil {
		users, err := u.userRepo.GetAllUsers(cfg.BatchId())
		if err != nil {
			log.Fatalf("failed to load users from db: %v", err)
		}

		for _, user := range users {
			if user.IsActivating(u.recordService.GetRefreshDays()) {
				u.userList.Add(user)
			}
		}
	}
}

func (u *UserService) Run() {
	u.scheduler.Add("user_service_tick", 100*time.Millisecond, u.tick)
}

func (u *UserService) onUserRefreshed(*data.UserRefreshEvent) {
	u.createUser()
}
func (u *UserService) newUserId() string {
	id := u.idGen.NextId()
	return "Urb" + strconv.FormatInt(id, 36)
}

func (u *UserService) randomBehaviours() []*bot.UserBehaviour {
	// 根据留存率设置，随机用户行为
	runningDays := u.recordService.GetRefreshDays()

	bs := make([]*bot.UserBehaviour, 0)
	//先增加一个当日登陆的行为
	bs = append(bs, &bot.UserBehaviour{
		OnlineTimeSetting: bot.OnlineTimeSetting{
			Min: 1,
			Max: 30,
		},
		ActiveSetting: bot.ActiveSetting{
			Days:               runningDays,
			Login:              1,
			ActiveTimePerLogin: 0,
		},
	})

	//if conf.LC().EnvCfg.IsDev() {
	//	bs[0].ActiveSetting.PayAmount = conf.LC().BotConfig.RandomTopUpOption(9999999)
	//}

	for d := 2; d <= 90; d++ {
		retention := u.retention[d]
		v := rand.Float64() * 100
		if v < retention {
			//用户当日会登录
			bs = append(bs, &bot.UserBehaviour{
				OnlineTimeSetting: bot.OnlineTimeSetting{
					Min: 1,
					Max: 30,
				},
				ActiveSetting: bot.ActiveSetting{
					Days:               runningDays + d - 1,
					Login:              1,
					ActiveTimePerLogin: 0,
				},
			})
		}
	}
	return bs
}

func (u *UserService) NewUser() *data.User {
	cid, sid := u.makeClientId()
	platform := u.randomUserPlatform()
	uaIdx := u.uaMgr.RandomUA(platform)
	ua := u.uaMgr.GetUA(uaIdx)

	now := time.Now().UnixMilli()
	bs := u.randomBehaviours()
	u.randomUserPayingBehaviour(bs)
	batchId := conf.LC().BotConfig.BatchId()
	user := &data.User{
		UserId:     u.newUserId(),
		ClientId:   cid,
		SessionId:  sid,
		BatchId:    batchId,
		SessionNo:  0,
		Language:   u.randomLanguage(),
		CreateTime: now,
		ClientUA:   ua,
		Behaviour:  bs,
		//BehaviourId:   bId,
		OnlineTime:    0,
		LastLoginTime: 0,
		NextLoginTime: now,
		LoginCount:    0,
		ActiveDays:    0,
		Status:        data.Waiting,
	}
	return user
}

func (u *UserService) createUser() *data.User {
	user := u.NewUser()
	u.userList.Add(user)
	u.userRepo.SaveOrUpdate(user)
	data.NewUserEvents.Emit(data.NewNewUserEvent(user))
	return user
}

// randomUserPayingBehaviour 随机用户付费行为，填入bs中
func (u *UserService) randomUserPayingBehaviour(bs []*bot.UserBehaviour) []*bot.UserBehaviour {
	cfg := conf.LC().BotConfig

	pay7 := cfg.PayingUserRate[0]
	pay30 := cfg.PayingUserRate[1]

	var dayRange *conf.Range

	rnd := rand.Intn(10000)
	if rnd <= pay7 {
		//用户会在1-7日付费
		dayRange = &conf.Range{
			Min: 1,
			Max: 7,
		}
	} else if rnd <= pay30 {
		//用户会在8-30日付费
		dayRange = &conf.Range{
			Min: 8,
			Max: 30,
		}
	}

	if dayRange == nil {
		//用户不会付费
		return bs
	}

	payingAmount := cfg.RandomPayingAmount()
	payAmount := (rand.Intn(payingAmount.Range.Max-payingAmount.Range.Min+1) + payingAmount.Range.Min) * 100 //单位分

	curve := makeCurve(dayRange)

	// 随机一个付费的日子
	payDay := curve.Random() + dayRange.Min

	var behaviour *bot.UserBehaviour
	targetDay := payDay - 1 + u.recordService.GetRefreshDays()
	maxDay := dayRange.Max - 1 + u.recordService.GetRefreshDays()
	for _, b := range bs {
		if b.ActiveSetting.Days == targetDay {
			behaviour = b
			break
		}
	}

	if behaviour == nil {
		//此人当日不登录，加一个
		behaviour = &bot.UserBehaviour{
			OnlineTimeSetting: bot.OnlineTimeSetting{
				Min: 1,
				Max: 30,
			},
			ActiveSetting: bot.ActiveSetting{
				Days:               targetDay,
				Login:              1,
				ActiveTimePerLogin: 0,
			},
		}
		bs = append(bs, behaviour)
	}
	sort.Slice(bs, func(i, j int) bool {
		return bs[i].ActiveSetting.Days < bs[j].ActiveSetting.Days
	})

	// 所有targetDay之后，range.max之前的登陆行为，随机分配所有付费金额，至少有一个targetDay的行为
	filtered := make([]*bot.UserBehaviour, 0)
	for _, b := range bs {
		if b.ActiveSetting.Days >= targetDay && b.ActiveSetting.Days <= maxDay {
			filtered = append(filtered, b)
		}
	}

	for i, b := range filtered {
		if i == len(filtered)-1 {
			b.ActiveSetting.PayAmount = cfg.ClosestTopUpOption(payAmount)
		} else {
			// 随机分配付费金额
			amount := cfg.RandomTopUpOption(payAmount)
			b.ActiveSetting.PayAmount = amount
			payAmount -= amount
		}
	}

	return bs
}

func makeCurve(dayRange *conf.Range) *utils.Weight {
	curve := make([]int, dayRange.Max-dayRange.Min+1)
	totalDays := dayRange.Max - dayRange.Min + 1

	// 前高后低的权重分布
	//for i := 0; i < totalDays; i++ {
	//	curve[i] = (totalDays - i) * 100 / totalDays // 权重按比例递减
	//}

	//for i := 0; i < totalDays; i++ {
	//	curve[i] = (totalDays - i) * (totalDays - i) * 100 / (totalDays * totalDays) // 权重按平方比例递减
	//}
	//三次曲线
	for i := 0; i < totalDays; i++ {
		curve[i] = (totalDays - i) * (totalDays - i) * (totalDays - i) * 10000 / (totalDays * totalDays * totalDays) // 权重按立方比例递减
	}

	return &utils.Weight{
		Weights: curve,
	}
}

func (u *UserService) loginUser(user *data.User) {
	day := u.recordService.GetRefreshDays()
	behaviour := user.GetUserBehaviour(day)
	// 计算用户在线时间，单位为毫秒，基于行为的在线时间设置范围
	unit := float64(60000)
	if conf.LC().EnvCfg.IsDev() {
		unit = float64(1000) //测试用，按秒算
	}
	t := int64(unit * (rand.Float64()*float64(behaviour.OnlineTimeSetting.Max-behaviour.OnlineTimeSetting.Min) + float64(behaviour.OnlineTimeSetting.Min)))
	user.OnLogin(t)
	data.UserLoginEvents.Emit(data.NewUserLoginEvent(user))
	if behaviour.ActiveSetting.PayAmount > 0 && !user.IsPaid(day) {
		// 付费行为
		user.OnPay(day, behaviour.ActiveSetting.PayAmount)
		item := conf.LC().BotConfig.TopUpItemName(behaviour.ActiveSetting.PayAmount)
		data.UserPaidEvents.Emit(data.NewPaidEvent(user, day, behaviour.ActiveSetting.PayAmount, item))
	}
	u.userRepo.SaveOrUpdate(user)
}

func (u *UserService) logoffUser(user *data.User) {
	user.OnLogoff()
	u.calcNextLoginTime(user)
	u.userRepo.SaveOrUpdate(user)
	data.UserLogoutEvents.Emit(data.NewUserLogoutEvent(user))
}

func (u *UserService) calcNextLoginTime(user *data.User) {
	runningDays := u.recordService.GetRefreshDays()
	var nextBehaviour *bot.UserBehaviour
	for _, behaviour := range user.Behaviour {
		if behaviour.ActiveSetting.Days > runningDays {
			nextBehaviour = behaviour
			break
		}
	}

	if nextBehaviour != nil {
		// 计算用户在线时间，单位为毫秒，基于行为的在线时间设置范围
		d := nextBehaviour.ActiveSetting.Days - 1
		st := conf.LC().BotConfig.StartTime()
		st = time.Date(st.Year(), st.Month(), st.Day(), 0, 0, 0, 0, st.Location())
		st = st.Add(time.Duration(d) * time.Hour * 24)
		t := st.UnixMilli() + rand.Int63n(23*3600*1000)
		user.NextLoginTime = t
		user.LoginCount = 0
		user.Status = data.Waiting

		zap.S().Infof("用户下一次登录时间: %s", time.UnixMilli(t).Format("2006-01-02 15:04:05"))
	}
}

func (u *UserService) tick() {
	runningDays := u.recordService.GetRefreshDays()
	for _, user := range u.userList.Items() {
		if user.IsActivating(runningDays) {
			switch user.Status {
			case data.Offline:
				//不需要动作了
			case data.Online:
				// 当前在线
				if user.LastLoginTime+user.OnlineTime < time.Now().UnixMilli() {
					// 活动时间已满，下线
					u.logoffUser(user)
				}
			case data.Waiting:
				// 等待下一次登录
				if user.NextLoginTime <= time.Now().UnixMilli() {
					u.loginUser(user)
				}
			}
		}
	}
}

// deprecated
func (u *UserService) tickOld() {
	for _, user := range u.userList.Items() {
		if user.IsActivatingOld() {
			switch user.Status {
			case data.Offline:
				// 当前不在线，且今日有登录剩余次数，随机下一次登录时间
				behaviour := user.GetBehaviour()
				if user.NextLoginTime == 0 && user.LoginCount < behaviour.ActiveSetting.Login {
					now := conf.LC().BotConfig.NowTime()
					t1 := now.UnixMilli()
					endOfDay := time.Date(now.Year(), now.Month(), now.Day(), 23, 0, 0, 0, now.Location())
					t2 := endOfDay.UnixMilli()

					var t int64
					if t2 < t1 {
						t = t1 + rand.Int63n(3600000)
					} else {
						t = t1 + rand.Int63n(t2-t1)
					}

					user.NextLoginTime = t
					user.Status = data.Waiting
					zap.S().Infof("用户下一次登录时间: %s", time.UnixMilli(t).Format("2006-01-02 15:04:05"))
				}
			case data.Online:
				// 当前在线
				if user.LastLoginTime+user.OnlineTime < time.Now().UnixMilli() {
					// 活动时间已满，下线
					u.logoffUser(user)
				}
			case data.Waiting:
				// 等待下一次登录
				if user.NextLoginTime <= time.Now().UnixMilli() {
					u.loginUser(user)
				}
			}
		}
	}
}
func (u *UserService) makeClientId() (cid, sid string) {
	cId := fmt.Sprintf("%d", 10001234+rand.Intn(1991234567))
	sId := fmt.Sprintf("%d", time.Now().Unix())
	return cId, sId
}

func (u *UserService) randomUserPlatform() string {
	botConfig := conf.LC().BotConfig
	total := 0
	for _, percent := range botConfig.PlatformPercent {
		total += percent
	}

	v := rand.Intn(total)
	p := 0
	index := 0
	for index = 0; index < len(botConfig.PlatformPercent); index++ {
		p += botConfig.PlatformPercent[index]
		if p >= v {
			break
		}
	}

	return botConfig.Platforms[index]
}

// randomLanguage 随机选择一个语言，根据配置中的权重
func (u *UserService) randomLanguage() string {
	botConfig := conf.LC().BotConfig
	totalWeight := 0

	// 计算总权重
	for _, option := range botConfig.LanguageOptions {
		totalWeight += option.Weight
	}

	// 生成随机数
	randValue := rand.Intn(totalWeight)
	currentWeight := 0

	// 根据权重选择语言
	for _, option := range botConfig.LanguageOptions {
		currentWeight += option.Weight
		if randValue < currentWeight {
			return option.Language
		}
	}

	// 默认返回第一个语言（理论上不会到这里）
	return botConfig.LanguageOptions[0].Language
}
