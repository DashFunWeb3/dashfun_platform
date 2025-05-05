package test

import (
	"context"
	"firebase_bot/internal/conf"
	"firebase_bot/internal/data"
	"firebase_bot/internal/service"
	"github.com/dashfun_web3/common/tools"
	"testing"
)

type DayInfo struct {
	NewUsers     int // 新增用户
	ReturnUsers  int // 回访用户
	PaidNewUsers int // 新增付费用户
	PaidAmount   int // 总付费金额
}

// TestUsers 测试用户相关功能
func TestUsers(t *testing.T) {
	err := conf.LoadConfig()
	if err != nil {
		panic(err)
	}

	scheduler := tools.NewScheduler(context.TODO())
	recordService := service.NewRecordService(scheduler, nil)
	userService := service.NewUserService(scheduler, nil, service.NewUAMgr(), recordService)
	//不需要跑scheduler
	scheduler.StopAll()

	users := make([]*data.User, 0)

	simHours := 60 * 24

	totalUsers := 0

	dayInfo := make(map[int]*DayInfo)

	getDayInfo := func(day int) *DayInfo {
		di, ok := dayInfo[day]
		if !ok {
			di = &DayInfo{
				NewUsers:     0,
				ReturnUsers:  0,
				PaidNewUsers: 0,
			}
			dayInfo[day] = di
		}
		return di
	}

	for h := 0; h < simHours; h++ {
		r := recordService.GetRecord()
		r.RunningHoursOverwrite = h
		r.HourOfDay = 0

		target := recordService.GetCurrHourCountTarget()
		day := recordService.GetRefreshDays()

		for i := 0; i < target; i++ {
			u := userService.NewUser()
			users = append(users, u)
			totalUsers++

			di := getDayInfo(day)
			di.NewUsers++

			for idx, behaviour := range u.Behaviour {
				if idx == 0 {
					if behaviour.ActiveSetting.PayAmount > 0 {
						di.PaidNewUsers++
						di.PaidAmount += behaviour.ActiveSetting.PayAmount
					}
				} else {
					d := behaviour.ActiveSetting.Days
					di := getDayInfo(d)
					di.ReturnUsers++
					if behaviour.ActiveSetting.PayAmount > 0 {
						di.PaidAmount += behaviour.ActiveSetting.PayAmount
					}
				}
			}

		}

		//t.Logf("Running: 第 %d 天 %d 点  target %d", recordService.GetRefreshDays(), recordService.GetCurrHour(), recordService.GetCurrHourCountTarget())
	}

	newUsers := 0     //新增用户
	retentionD2 := 0  //次日登陆人数
	retentionD7 := 0  //7日登陆人数
	retentionD30 := 0 //30日登陆人数

	payCount7 := 0     //7日付费人数
	payAmount7 := 0    //7日付费金额
	lvt7 := float64(0) //7日LTV

	calcDay := 1

	for _, user := range users {
		userPaid := false
		if user.Behaviour[0].ActiveSetting.Days == calcDay {
			newUsers++
			if user.Behaviour[0].ActiveSetting.PayAmount > 0 {
				payAmount7 += user.Behaviour[0].ActiveSetting.PayAmount
				userPaid = true
			}

			for idx, behaviour := range user.Behaviour {
				if idx == 0 {
					continue
				}
				if behaviour.ActiveSetting.Days == calcDay+1 {
					retentionD2++
				}
				if behaviour.ActiveSetting.Days == calcDay+7 {
					retentionD7++
				}
				if behaviour.ActiveSetting.Days == calcDay+30 {
					retentionD30++
				}
				if behaviour.ActiveSetting.PayAmount > 0 {
					payAmount7 += behaviour.ActiveSetting.PayAmount
					userPaid = true
				}
			}

			if userPaid {
				payCount7++
			}
		}
	}

	lvt7 = float64(payAmount7) / float64(newUsers)

	t.Logf("新增用户: %d\n", newUsers)
	t.Logf("次日留存: %d %.2f%%\n", retentionD2, float64(retentionD2)/float64(newUsers)*100)
	t.Logf("7日留存: %d %.2f%%\n", retentionD7, float64(retentionD7)/float64(newUsers)*100)
	t.Logf("30日留存: %d %.2f%%\n", retentionD30, float64(retentionD30)/float64(newUsers)*100)
	t.Logf("7日付费人数: %d\n", payCount7)
	t.Logf("7日付费金额: %.2f\n", float64(payAmount7)/100)
	t.Logf("7日付费率: %.2f%%\n", float64(payCount7)/float64(newUsers)*100)
	t.Logf("7日LTV: %.2f\n", lvt7/100)

}
