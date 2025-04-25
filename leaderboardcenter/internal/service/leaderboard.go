package service

import (
	"github.com/dashfun_web3/common/snowflake"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common_data"
	"leaderboardcenter/internal/data"
	"leaderboardcenter/internal/repo"
	"log"
	"strconv"
	"sync"
	"time"
)

type LeaderboardService struct {
	dataRepo  repo.LeaderboardDataRepo
	scoreRepo repo.LeaderboardScoreRepo
	scheduler *tools.Scheduler
	idGen     *snowflake.Worker

	// leaderboards key is leaderboardName
	leaderboards     map[string]*data.LeaderboardData
	leaderboardsLock sync.RWMutex
}

func NewLeaderboardService(dataRepo repo.LeaderboardDataRepo, scoreRepo repo.LeaderboardScoreRepo, scheduler *tools.Scheduler) *LeaderboardService {
	s := &LeaderboardService{
		dataRepo:  dataRepo,
		scoreRepo: scoreRepo,
		scheduler: scheduler,
	}
	s.init()
	return s
}

func (s *LeaderboardService) init() {
	s.idGen = snowflake.Must(snowflake.GetWorker(common_data.WorkerLeaderboardId))
	leaderboards, err := s.dataRepo.GetAllLeaderboards()
	if err != nil {
		log.Panicf("get all leaderboards error: %v", err)
	}
	s.leaderboards = make(map[string]*data.LeaderboardData)
	for _, lb := range leaderboards {
		s.leaderboards[lb.Name] = lb
	}
}

func (s *LeaderboardService) newLeaderboardId() string {
	id := s.idGen.NextId()
	return "Lb" + strconv.FormatInt(id, 36)
}

func (s *LeaderboardService) CreateLeaderboard(name, gameId string, periodType data.LeaderboardPeriodType, scoreType string) (*data.LeaderboardData, error) {
	leaderboardData := &data.LeaderboardData{
		Id:         s.newLeaderboardId(),
		Name:       name,
		GameId:     gameId,
		PeriodType: periodType,
		ScoreType:  scoreType,
		ResetTime:  GetResetTime(time.Now(), periodType),
	}

	return s.dataRepo.SaveOrUpdate(leaderboardData)
}

func GetResetTime(t time.Time, periodType data.LeaderboardPeriodType) int64 {
	if periodType == data.LeaderboardPeriod_Forever {
		return 0
	}
	switch periodType {
	case data.LeaderboardPeriod_Daily:
		return GetEndOfDay(t).Unix()
	case data.LeaderboardPeriod_Weekly:
		return GetEndOfWeek(time.Now()).Unix()
	case data.LeaderboardPeriod_Monthly:
		return GetEndOfMonth(time.Now()).Unix()
	case data.LeaderboardPeriod_Yearly:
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
