package conf

import (
	"log"
	"time"
)

type Range struct {
	Min int `yaml:"min"` //最小值
	Max int `yaml:"max"` //最大值
}

// DailyUserInc 每天新增用户的设置，30天之内的
type DailyUserInc struct {
	Day        *Range `yaml:"day"`         //时间范围
	Inc        int    `yaml:"inc"`         //总新增百分比，相对TargetMAU的百分比
	DayPercent []int  `yaml:"day_percent"` //每日百分比，长度应和Day的范围相同，总和应符合100%
}

// KeepUserInc 保持MAU的新增用户设置，30天之后的
// 30天之后的新增用户不需要设置值，会根据TargetMAU和前30天的新增用户自动计算
// 此处只需给出一个波动百分比
type KeepUserInc struct {
	KeepInc        int    `yaml:"keep_inc"`        //保持新增的数量
	VibratePercent *Range `yaml:"vibrate_percent"` //波动百分比
}

type BotConfig struct {
	TotalPercent       int             `yaml:"total_percent"`        //全局分摊百分比
	TotalPercentRandom int             `yaml:"total_percent_random"` //随机浮动百分比上限
	TargetMAU          int             `yaml:"target_mau"`           //目标 MAU
	DailyUsersInc      []*DailyUserInc `yaml:"daily_users_inc"`      // 30天内的新增设置
	KeepUserInc        *KeepUserInc    `yaml:"keep_user_inc"`        // 30天之后保持MAU的新增设置
	Retention          []int           `yaml:"retention"`            //留存率，次日，7日，30日留存率，长度应符合3
	StartDate          string          `yaml:"start_date"`           //刷新开始的日期时间，格式为 YYYY-MM-DD HH:MM:SS，UTC
	RunningTimezone    string          `yaml:"running_timezone"`     //运行时区,IANA 时区名
	Platforms          []string        `yaml:"platforms"`            //平台列表
	PlatformPercent    []int           `yaml:"platform_percent"`     //平台分摊百分比
	TimeSetting        map[int]int     `yaml:"time_setting"`         //各个时间段人数的比例配置,单位千分之，长度应符合24小时

	//以下是旧的参数，不需要了
	//deprecated
	TotalUsers int `yaml:"total_users"` // 总用户数
	//deprecated
	RunningDays int `yaml:"running_days"` //总共运行天数，暂时不用这个参数了
	//deprecated
	DailyInc []int `yaml:"daily_inc"` //每日新增百分比，长度应符合测试天数，总和应符合100%
}

// NowTime 返回当前时间，时区为配置文件中的时区
func (b *BotConfig) NowTime() time.Time {
	n := time.Now().UTC()
	l, err := time.LoadLocation(b.RunningTimezone)
	if err != nil {
		log.Fatal(err)
	}
	return n.In(l)
}

// ToTime 将时间戳转换为配置文件中的时区，时间戳是毫秒级的
func (b *BotConfig) ToTime(timestamp int64) time.Time {
	l, err := time.LoadLocation(b.RunningTimezone)
	if err != nil {
		log.Fatal(err)
	}
	return time.Unix(timestamp/1000, 0).In(l)
}

// BatchId 返回批次 ID，以起始日期做为批次 ID
func (b *BotConfig) BatchId() string {
	return b.StartTime().Format("2006-01-02")
}

// StartTime 返回开始时间，时区为配置文件中的时区，并且精确到小时
func (b *BotConfig) StartTime() time.Time {
	l, err := time.LoadLocation(b.RunningTimezone)
	if err != nil {
		log.Fatal(err)
	}
	var startTime time.Time
	if b.StartDate != "" {
		startTime, err = time.ParseInLocation("2006-01-02 15:04:05", b.StartDate, time.UTC)
		if err != nil {
			log.Fatal(err)
		}
		startTime = startTime.In(l)
	} else {
		startTime = time.Now().UTC().In(l)
	}

	return time.Date(startTime.Year(), startTime.Month(), startTime.Day(), startTime.Hour(), 0, 0, 0, l)
}
