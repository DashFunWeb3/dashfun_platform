package data

import "time"

type DayRefreshCount struct {
	Day       int   `bson:"day"`        // 刷新日，从0开始
	HourCount []int `bson:"hour_count"` // 刷新小时信息，0-23，对应每个小时的刷新数量
}

// Record Service, 用于记录已刷用户和产生刷新用户事件，不存库
type Record struct {
	DayRefreshCount       []DayRefreshCount // 每天的刷新数量
	TargetPercent         int               // 总目标百分比,1-100
	HourOfDay             int               // 当前刷新的小时
	StartTime             int64             // 刷新开始的时间
	RunningHoursOverwrite int               // 运行小时数覆盖，0表示不覆盖
}

// RunningHours 计算当前运行的小时数
func (r *Record) RunningHours() int {
	if r.StartTime == 0 {
		return 0
	}

	// 计算当前时间与开始时间的差值
	curr := time.Now().UnixMilli()
	h := (curr - r.StartTime) / 1000 / 3600
	if r.RunningHoursOverwrite > 0 {
		h = int64(r.RunningHoursOverwrite)
	}
	return int(h)
}

// RecordSave RecordService需要被保存的数据
type RecordSave struct {
	BatchId         string            `bson:"_id"`               // 批次id
	AmountSetting   []int             `bson:"amount_setting"`    // 每天的刷新数量设置
	DayRefreshCount []DayRefreshCount `bson:"day_refresh_count"` // 每天的刷新数量
}
