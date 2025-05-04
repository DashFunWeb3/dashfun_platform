package service

import (
	"github.com/dashfun_web3/common_data"
	"time"
)

func GetResetTime(t time.Time, periodType common_data.LeaderboardPeriodType) int64 {
	if periodType == common_data.LeaderboardPeriod_Forever {
		return 0
	}
	switch periodType {
	case common_data.LeaderboardPeriod_Daily:
		return GetEndOfDay(t).Unix()
	case common_data.LeaderboardPeriod_Weekly:
		return GetEndOfWeek(time.Now()).Unix()
	case common_data.LeaderboardPeriod_Monthly:
		return GetEndOfMonth(time.Now()).Unix()
	case common_data.LeaderboardPeriod_Yearly:
		return GetEndOfYear(time.Now()).Unix()
	default:
		return 0
	}
}

func GetEndOfDay(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.UTC)
}

// GetEndOfWeek 获取当前时间所在周的结束时间（周日 23:59:59）
func GetEndOfWeek(t time.Time) time.Time {
	t = t.UTC()
	// 获取当前时间是周几（0 表示周日，1 表示周一，依此类推）
	weekday := t.Weekday()
	// 计算距离周日的天数差
	daysUntilSunday := (7 - int(weekday)) % 7
	// 获取周日的时间
	endOfWeek := t.AddDate(0, 0, daysUntilSunday)
	// 设置时间为当天的 23:59:59 (UTC)
	return time.Date(endOfWeek.Year(), endOfWeek.Month(), endOfWeek.Day(), 23, 59, 59, 0, time.UTC)
}

// GetEndOfMonth 获取当前时间所在月的最后一天 23:59:59
func GetEndOfMonth(t time.Time) time.Time {
	t = t.UTC()
	// 获取下个月的第一天
	nextMonth := t.AddDate(0, 1, -t.Day()+1)
	// 获取本月最后一天
	lastDayOfMonth := nextMonth.AddDate(0, 0, -1)
	// 设置时间为当天的 23:59:59 (UTC)
	return time.Date(lastDayOfMonth.Year(), lastDayOfMonth.Month(), lastDayOfMonth.Day(), 23, 59, 59, 0, time.UTC)
}

// GetEndOfYear 获取当前时间所在年的最后一天 23:59:59
func GetEndOfYear(t time.Time) time.Time {
	t = t.UTC()
	// 设置时间为当年的 12 月 31 日 23:59:59 (UTC)
	return time.Date(t.Year(), 12, 31, 23, 59, 59, 0, time.UTC)
}
