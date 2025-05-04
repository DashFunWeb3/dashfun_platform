package service

import (
	"fmt"
	"github.com/dashfun_web3/common/tools/collections"
	"github.com/dashfun_web3/common_data"
	"leaderboardcenter/internal/repo"
	"sync"
)

type LeaderboardScoreProcessor interface {
	init(leaderboard *common_data.LeaderboardData, redisService *RedisService, scoreRepo repo.LeaderboardScoreRepo, historyRepo repo.LeaderboardHistoryRepo)
	GetLeaderboardData() *common_data.LeaderboardData                    // 获取排行榜信息
	SetUserScore(userId string, score int64) error                       // 设置用户的分数
	AddUserScore(userId string, delta int64) (int64, error)              // 增加用户的分数
	GetUserRank(userId string) (*common_data.LeaderboardRankData, error) // 获取用户的排名和分数
	GetTopN(n int64) ([]*common_data.LeaderboardRankData, error)         // 获取排行榜前N名
	Reset() error                                                        // 重置排行榜数据，在排行榜周期结束时调用
}

type LeaderboardScoreProcessorBase struct {
	LeaderboardData *common_data.LeaderboardData
	RedisService    *RedisService
	ScoreRepo       repo.LeaderboardScoreRepo
	HistoryRepo     repo.LeaderboardHistoryRepo
}

func (l *LeaderboardScoreProcessorBase) init(leaderboard *common_data.LeaderboardData, redisService *RedisService, scoreRepo repo.LeaderboardScoreRepo, historyRepo repo.LeaderboardHistoryRepo) {
	l.LeaderboardData = leaderboard
	l.RedisService = redisService
	l.ScoreRepo = scoreRepo
	l.HistoryRepo = historyRepo
}

func (l *LeaderboardScoreProcessorBase) LeaderboardKey() string {
	return fmt.Sprintf("leaderboard_%s_%s_%s", l.LeaderboardData.Name, common_data.LeaderboardPeriodTypeToString(l.LeaderboardData.PeriodType), l.LeaderboardData.ScoreType)
}

func (l *LeaderboardScoreProcessorBase) GetLeaderboardData() *common_data.LeaderboardData {
	return l.LeaderboardData
}

type LeaderboardScoreProcessorService struct {
	// processors leaderboard name to processor
	redisService *RedisService
	scoreRepo    repo.LeaderboardScoreRepo
	historyRepo  repo.LeaderboardHistoryRepo
	// processors leaderboard name to processor
	processors     collections.Map[string, LeaderboardScoreProcessor]
	processorsLock sync.RWMutex
}

func NewLeaderboardScoreProcessorService(scoreRepo repo.LeaderboardScoreRepo, historyRepo repo.LeaderboardHistoryRepo, redisService *RedisService) *LeaderboardScoreProcessorService {
	return &LeaderboardScoreProcessorService{
		scoreRepo:    scoreRepo,
		historyRepo:  historyRepo,
		redisService: redisService,
		processors:   collections.NewUnsafeMap[string, LeaderboardScoreProcessor](),
	}
}

func (l *LeaderboardScoreProcessorService) GetProcessor(leaderboardData *common_data.LeaderboardData) LeaderboardScoreProcessor {
	l.processorsLock.Lock()
	defer l.processorsLock.Unlock()

	p, exist := l.processors.Get(leaderboardData.Name)
	if exist {
		return p
	}

	//if leaderboardData.PeriodType == data.LeaderboardPeriod_Forever {
	//	p = &processor.LeaderboardScoreProcessorForever{}
	//} else {
	p = NewLeaderboardScoreProcessorPeriod(leaderboardData.PeriodType)
	//}
	p.init(leaderboardData, l.redisService, l.scoreRepo, l.historyRepo)
	return p
}

func (l *LeaderboardScoreProcessorService) GetProcessorsByScoreType(scoreType string) []LeaderboardScoreProcessor {
	l.processorsLock.RLock()
	defer l.processorsLock.RUnlock()
	var processors []LeaderboardScoreProcessor
	l.processors.Range(func(key string, value LeaderboardScoreProcessor) bool {
		if value.GetLeaderboardData().ScoreType == scoreType {
			processors = append(processors, value)
		}
		return true
	})
	return processors
}
