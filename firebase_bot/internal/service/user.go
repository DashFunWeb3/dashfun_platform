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
	for i := 2; i <= 7; i++ {
		retention[i] = utils.Lerp(float64(cfg.Retention[0]), float64(cfg.Retention[1]), float64(i-2)/5, 2)
	}
	for i := 8; i <= 30; i++ {
		retention[i] = utils.Lerp(float64(cfg.Retention[1]), float64(cfg.Retention[2]), float64(i-7)/23, 2)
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

	//load all users from db
	users, err := u.userRepo.GetAllUsers(cfg.BatchId())
	if err != nil {
		log.Fatalf("failed to load users from db: %v", err)
	}

	u.userList = collections.NewSynchronizedList[*data.User]()
	for _, user := range users {
		if user.IsActivating(u.recordService.GetRefreshDays()) {
			u.userList.Add(user)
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
			Max: 20,
		},
		ActiveSetting: bot.ActiveSetting{
			Days:               runningDays,
			Login:              1,
			ActiveTimePerLogin: 0,
		},
	})

	for d := 2; d <= 90; d++ {
		retention := u.retention[d]
		v := rand.Float64() * 100
		if v < retention {
			//用户当日会登录
			bs = append(bs, &bot.UserBehaviour{
				OnlineTimeSetting: bot.OnlineTimeSetting{
					Min: 1,
					Max: 60,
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

func (u *UserService) createUser() *data.User {
	cid, sid := u.makeClientId()
	platform := u.randomUserPlatform()
	uaIdx := u.uaMgr.RandomUA(platform)
	ua := u.uaMgr.GetUA(uaIdx)

	now := time.Now().UnixMilli()
	bs := u.randomBehaviours()
	batchId := conf.LC().BotConfig.BatchId()
	user := &data.User{
		UserId:     u.newUserId(),
		ClientId:   cid,
		SessionId:  sid,
		BatchId:    batchId,
		SessionNo:  0,
		Language:   "en-US", //TODO: 语言随机化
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

	u.userList.Add(user)
	u.userRepo.SaveOrUpdate(user)
	data.NewUserEvents.Emit(data.NewNewUserEvent(user))
	return user
}
func (u *UserService) loginUser(user *data.User) {
	behaviour := user.GetUserBehaviour(u.recordService.GetRefreshDays())
	// 计算用户在线时间，单位为毫秒，基于行为的在线时间设置范围
	unit := float64(60000)
	if conf.LC().EnvCfg.IsDev() {
		unit = float64(1000) //测试用，按秒算
	}
	t := int64(unit * (rand.Float64()*float64(behaviour.OnlineTimeSetting.Max-behaviour.OnlineTimeSetting.Min) + float64(behaviour.OnlineTimeSetting.Min)))
	user.OnLogin(t)
	u.userRepo.SaveOrUpdate(user)
	data.UserLoginEvents.Emit(data.NewUserLoginEvent(user))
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
		t := st.UnixMilli() + rand.Int63n(24*3600*1000)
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
