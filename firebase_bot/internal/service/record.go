package service

import (
	"firebase_bot/internal/conf"
	"firebase_bot/internal/data"
	"firebase_bot/internal/repo"
	"firebase_bot/internal/utils"
	"github.com/dashfun_web3/common/tools"
	"go.uber.org/zap"
	"math"
	"math/rand"
	"time"
)

// RecordService 记录服务
// 负责根据设置，定时刷新定量用户，数据不需要持久化，会根据startData和运行天数来计算，误差1小时内，可接受
type RecordService struct {
	record              *data.Record
	lastRefreshTime     int64       // 上次刷新的时间
	refreshInterval     int         // 刷新间隔
	startDate           time.Time   // 刷新开始的日期
	amountSetting       []int       // 每天的刷新数量设置
	timeSetting         map[int]int // 每个小时的刷新数量设置
	targetPercentRandom int         // 目标百分比随机值
	percentFactor       int         // 百分比因子，每小时随机一次
	recordRepo          repo.RecordRepo
	scheduler           *tools.Scheduler
	recordSave          *data.RecordSave
}

func NewRecordService(scheduler *tools.Scheduler, recordRepo repo.RecordRepo) *RecordService {
	rs := &RecordService{
		recordRepo: recordRepo,
		scheduler:  scheduler,
	}
	rs.init()
	return rs
}

func (rs *RecordService) onSaveChanged() {
	cfg := conf.LC().BotConfig
	rs.recordSave = &data.RecordSave{
		BatchId:         cfg.BatchId(),
		AmountSetting:   rs.amountSetting,
		DayRefreshCount: rs.record.DayRefreshCount,
	}
	if rs.recordRepo != nil {
		err := rs.recordRepo.SaveOrUpdate(rs.recordSave)
		if err != nil {
			zap.S().Errorf("保存刷新数量设置失败：%s", err.Error())
		}
	}
}

func (rs *RecordService) init() {

	cfg := conf.LC().BotConfig
	now := cfg.NowTime()
	startTime := cfg.StartTime()

	// 初始化刷新记录
	rs.record = &data.Record{
		DayRefreshCount:       make([]data.DayRefreshCount, 0),
		HourOfDay:             now.Hour(),
		StartTime:             startTime.UnixMilli(),
		TargetPercent:         utils.CheckZero(cfg.TotalPercent, 100),
		RunningHoursOverwrite: 0,
	}

	rs.targetPercentRandom = cfg.TotalPercentRandom
	rs.timeSetting = cfg.TimeSetting
	var save *data.RecordSave
	if rs.recordRepo != nil {
		save, _ = rs.recordRepo.GetRecord(cfg.BatchId())
	}

	day30amount := make([]int, 30)
	// 计算每天的刷新数量
	for _, inc := range cfg.DailyUsersInc {
		for day := inc.Day.Min; day <= inc.Day.Max; day++ {
			idx := day - inc.Day.Min
			idx = min(idx, len(inc.DayPercent)-1)
			dayP := float64(inc.DayPercent[idx])
			incP := inc.Inc
			dayP = utils.Percent(incP, dayP)
			amount := int(math.Round(utils.Percent(cfg.TargetMAU, dayP)))
			if day > len(day30amount) {
				day30amount = append(rs.amountSetting, amount)
			} else {
				day30amount[day-1] = amount
			}
		}
	}

	v := 0
	for _, a := range day30amount {
		if a != 0 {
			v = a
			break
		}
	}

	// 填补空值
	for i, a := range day30amount {
		if a == 0 {
			day30amount[i] = v
		} else {
			v = a
		}
	}

	if save != nil && len(save.AmountSetting) > len(day30amount) {
		rs.amountSetting = append(day30amount, save.AmountSetting[len(day30amount):]...)
	} else {
		rs.amountSetting = day30amount
	}

	if save != nil && save.DayRefreshCount != nil {
		rs.record.DayRefreshCount = save.DayRefreshCount
	}

	rs.onSaveChanged()

	//amt := cfg.TotalUsers
	//
	//for day := 0; day < cfg.RunningDays; day++ {
	//	l := len(cfg.DailyInc)
	//	idx := min(day, l-1)
	//	//Old 指定总新增数，和每天的百分比
	//	//dayAmt := utils.Percent(amt, cfg.DailyInc[idx])
	//	//rs.amountSetting[day] = dayAmt
	//
	//	//New 直接指定每天的日新增，精准控制
	//
	//}

	rs.randomTargetFactor()
	rs.checkHourOfDay()
	rs.checkRecordCount()
	rs.updateRefreshInterval()

	rs.lastRefreshTime = 0
	rs.startDate = startTime
	formater := startTime.Format("2006-01-02 15:04:05")
	zap.S().Infof("---开始刷新 起始日期[%s]-----", formater)

	rs.logRefreshDetail()
	zap.S().Infof("当前小时刷新间隔：%ds", rs.refreshInterval/1000)
}

// GetRecord 为了给test使用的
func (rs *RecordService) GetRecord() *data.Record {
	return rs.record
}

func (rs *RecordService) randomTargetFactor() {
	if rs.targetPercentRandom == 0 {
		rs.percentFactor = 100
		return
	}
	ps := utils.Percent(rs.targetPercentRandom*2, rand.Intn(101))
	rs.percentFactor = 100 + (ps - rs.targetPercentRandom)
}

func (rs *RecordService) getTargetPercent() int {
	//return utils.Percent(rs.record.TargetPercent, rs.percentFactor)
	return rs.record.TargetPercent
}

func (rs *RecordService) updateRefreshInterval() {
	target := rs.GetCurrHourCountTarget()
	done := rs.GetCurrHourCount()
	sub := target - done // 本小时剩余刷新量

	if sub <= 0 {
		rs.refreshInterval = 1000
		return
	}

	remaining := 60 - time.Now().Minute() // 本小时剩余分钟
	interval := int(float64(remaining*60) / float64(sub) * 1000)

	if interval > 300000 {
		// 最多间隔5分钟
		interval = 300000
	}

	rs.refreshInterval = interval
}

func (rs *RecordService) checkHourOfDay() {
	h := conf.LC().BotConfig.NowTime().Hour()
	if rs.record.HourOfDay != h {
		rs.record.HourOfDay = h
		rs.updateRefreshInterval()
		rs.onHourChanged()
	}
}
func (rs *RecordService) logRefreshDetail() {
	if rs.GetRefreshDays() < 0 {
		return
	}
	zap.S().Infof("[分摊%d%%] 第%d刷新日\t第%d刷新时段\t当前时间%d点\t当前小时完成量 %d/%d\t今日完成量 %d/%d\t总完成量 %d/%d",
		rs.getTargetPercent(),
		rs.GetRefreshDays(),
		rs.GetRefreshHours(),
		rs.GetCurrHour(),
		rs.GetCurrHourCount(),
		rs.GetCurrHourCountTarget(),
		rs.GetTodaysCount(),
		rs.GetTodaysTarget(),
		rs.GetTotalCount(),
		rs.GetTotalTarget(),
	)
}

func (rs *RecordService) onHourChanged() {
	rs.randomTargetFactor()
	rs.logRefreshDetail()
	zap.S().Infof("当前小时刷新间隔：%fs", float64(rs.refreshInterval)/1000.0)
}

func (rs *RecordService) checkRecordCount() {
	if rs.record.DayRefreshCount == nil {
		rs.record.DayRefreshCount = []data.DayRefreshCount{}
	}
	days := rs.GetRefreshDays()
	for len(rs.record.DayRefreshCount) < days {
		rs.record.DayRefreshCount = append(rs.record.DayRefreshCount, data.DayRefreshCount{
			Day:       len(rs.record.DayRefreshCount),
			HourCount: make([]int, 24),
		})
	}
}

// GetDayCount 返回指定刷新日的刷新数量记录
// day 刷新日, 1-n，0表示取当前天数
func (rs *RecordService) GetDayCount(day int) []int {
	if day < 0 {
		return make([]int, 24)

	}
	if day == 0 {
		day = rs.GetRefreshDays()
	}
	rs.checkRecordCount()
	return rs.record.DayRefreshCount[day-1].HourCount
}

// GetRefreshDays 返回当前是第几刷新日
func (rs *RecordService) GetRefreshDays() int {
	d := int(rs.record.RunningHours()/24) + 1
	return d
}

// GetRefreshHours 返回当前刷新时段
func (rs *RecordService) GetRefreshHours() int {
	return (rs.record.RunningHours() % 24) + 1
}

// GetTodaysTarget 今日目标量
func (rs *RecordService) GetTodaysTarget() int {
	d := rs.GetRefreshDays() - 1
	t := rs.getDayTarget(d)
	return utils.Percent(t, rs.getTargetPercent())
}

// GetDayTarget 返回指定刷新日的目标量，d从0开始
func (rs *RecordService) getDayTarget(d int) int {
	if d >= len(rs.amountSetting) {
		//天数超过了设置了数据的天数
		//rs.amountSetting一定大于30天
		//计算当天的目标量
		cfg := conf.LC().BotConfig
		if d == 30 {
			//第31天，随机一个增量数值
			percent := rand.Intn(cfg.KeepUserInc.VibratePercent.Max-cfg.KeepUserInc.VibratePercent.Min+1) + cfg.KeepUserInc.VibratePercent.Min
			inc := utils.Percent(cfg.KeepUserInc.KeepInc, percent)
			rs.amountSetting = append(rs.amountSetting, inc)
		} else {
			dp2 := rs.amountSetting[d-2]                                                            // 前两天的新增量
			dp1 := rs.amountSetting[d-1]                                                            // 前一天的新增量
			previousPercent := int(math.Round(float64(dp1*100) / float64(cfg.KeepUserInc.KeepInc))) //前一天的新增比例

			dir := 1       // 增长方向
			if dp1 < dp2 { //前1天的新增量小于前2天的新增量，视为下行状态
				dir = -1
			}
			//previousPercent越接近cfg.KeepUserInc.VibratePercent的边界，方向变化越大
			l := (cfg.KeepUserInc.VibratePercent.Max - cfg.KeepUserInc.VibratePercent.Min) / 2
			m := cfg.KeepUserInc.VibratePercent.Min + l
			v := rand.Intn(l + 1)
			distance := 0
			if dir == 1 {
				//上行状态
				distance = cfg.KeepUserInc.VibratePercent.Max - previousPercent
			} else {
				distance = previousPercent - cfg.KeepUserInc.VibratePercent.Min
			}
			if v > distance {
				// 方向变化
				dir = -dir
			}

			percent := 0
			if dir == 1 {
				//上行，随机百分比一定大于previousPercent
				if previousPercent < m {
					percent = rand.Intn(m-previousPercent+1) + previousPercent
				} else {
					percent = rand.Intn(cfg.KeepUserInc.VibratePercent.Max-previousPercent+1) + previousPercent
				}
			} else {
				//下行，随机百分比一定小于previousPercent
				if previousPercent > m {
					percent = rand.Intn(previousPercent-m+1) + m
				} else {
					percent = rand.Intn(previousPercent-cfg.KeepUserInc.VibratePercent.Min+1) + cfg.KeepUserInc.VibratePercent.Min
				}
			}

			inc := utils.Percent(cfg.KeepUserInc.KeepInc, percent)
			rs.amountSetting = append(rs.amountSetting, inc)
		}
		rs.onSaveChanged()
	}
	if d < 0 {
		d = 0
	}
	return rs.amountSetting[d]
}

// GetTodaysCount 返回今日已完成量
func (rs *RecordService) GetTodaysCount() int {
	day := rs.GetRefreshDays()
	return utils.SumSlice(rs.GetDayCount(day))
}

// GetTotalTarget 返回总目标量
func (rs *RecordService) GetTotalTarget() int {
	total := utils.SumSlice(rs.amountSetting)
	return utils.Percent(total, rs.getTargetPercent())
	//return total
}

// GetTotalCount 返回总完成量
func (rs *RecordService) GetTotalCount() int {
	var total []int
	for _, day := range rs.record.DayRefreshCount {
		total = append(total, day.HourCount...)
	}
	return utils.SumSlice(total)
}

// GetCurrHour 返回当前时段
func (rs *RecordService) GetCurrHour() int {
	return rs.record.HourOfDay
}

// GetCurrHourCount 返回当前时段完成量
func (rs *RecordService) GetCurrHourCount() int {
	hour := rs.GetCurrHour()
	day := rs.GetRefreshDays()
	return rs.GetDayCount(day)[hour]
}

// GetCurrHourCountTarget 当前时段目标量
func (rs *RecordService) GetCurrHourCountTarget() int {
	hs := rs.GetCurrHour()
	todayTarget := rs.GetTodaysTarget()
	p := rs.timeSetting[hs]
	t := float64(todayTarget) * float64(p) / 1000.0
	return int(t)
}

// RecordOnce 记录一次刷新
func (rs *RecordService) RecordOnce() {
	hs := rs.record.HourOfDay
	rs.GetDayCount(0)[hs]++
	rs.onSaveChanged()
}

// Tick 每50毫秒调用一次
// 返回值：true 表示进行一次刷新
func (rs *RecordService) Tick() bool {
	t := time.Now().UnixMilli()
	if t < rs.startDate.UnixMilli() {
		// 还没开始
		return false
	}

	rs.checkHourOfDay()

	//cfg := conf.LC().BotConfig

	//endTime := rs.startDate.UnixMilli() + int64(cfg.RunningDays*86400*1000)
	//if endTime < t && !cfg.AlwaysRun {
	//	// 已结束
	//	return false
	//}

	if rs.lastRefreshTime+int64(rs.refreshInterval) < t {
		rs.lastRefreshTime = t
		target := rs.GetCurrHourCountTarget()
		done := rs.GetCurrHourCount()
		if done < target {
			rs.RecordOnce()
			rs.logRefreshDetail()
			return true
		}
	}
	return false
}

func (rs *RecordService) Run() {
	rs.scheduler.Add("record_service_tick", 50*time.Millisecond, func() {
		if rs.Tick() {
			data.UserRefreshEvents.Emit(data.UserRefreshEvt)
		}
	})
}

func (rs *RecordService) RunOnce() {
	data.UserRefreshEvents.Emit(data.UserRefreshEvt)
}
