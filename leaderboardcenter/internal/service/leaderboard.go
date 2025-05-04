package service

import (
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common/snowflake"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common/tools/collections"
	"github.com/dashfun_web3/common_data"
	"leaderboardcenter/internal/repo"
	"log"
	"strconv"
	"time"
)

type LeaderboardService struct {
	dataRepo         repo.LeaderboardDataRepo
	scoreRepo        repo.LeaderboardScoreRepo
	historyRepo      repo.LeaderboardHistoryRepo
	redisService     *RedisService
	scheduler        *tools.Scheduler
	idGen            *snowflake.Worker
	processorService *LeaderboardScoreProcessorService

	// leaderboards key is leaderboardName
	leaderboards collections.Map[string, *common_data.LeaderboardData]
}

func NewLeaderboardService(dataRepo repo.LeaderboardDataRepo, scoreRepo repo.LeaderboardScoreRepo, historyRepo repo.LeaderboardHistoryRepo, redisService *RedisService, processor *LeaderboardScoreProcessorService, scheduler *tools.Scheduler) *LeaderboardService {
	s := &LeaderboardService{
		dataRepo:         dataRepo,
		scoreRepo:        scoreRepo,
		historyRepo:      historyRepo,
		scheduler:        scheduler,
		processorService: processor,
		redisService:     redisService,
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
	s.leaderboards = collections.NewSynchronizedMap[string, *common_data.LeaderboardData]()
	for _, lb := range leaderboards {
		s.leaderboards.Set(lb.Name, lb)
	}

	s.scheduler.Add("leaderboard_reset_check", time.Minute*1, s.scheduleCheckReset)
}

func (s *LeaderboardService) newLeaderboardId() string {
	id := s.idGen.NextId()
	return "Lb" + strconv.FormatInt(id, 36)
}

func (s *LeaderboardService) GetLeaderboardById(id string) (*common_data.LeaderboardData, error) {
	var lb *common_data.LeaderboardData
	s.leaderboards.Range(func(key string, l *common_data.LeaderboardData) bool {
		if l.Id == id {
			lb = l
			return false
		}
		return true
	})
	if lb == nil {
		return nil, apperrors.ErrLeaderboardNotExisted
	}
	return lb, nil
}

func (s *LeaderboardService) GetLeaderboardByName(name string) (*common_data.LeaderboardData, error) {
	if lb, ok := s.leaderboards.Get(name); ok {
		return lb, nil
	}
	return nil, apperrors.ErrLeaderboardNotExisted
}

// CreateLeaderboardNX creates a new leaderboard if it does not exist.
func (s *LeaderboardService) CreateLeaderboardNX(name, gameId string, periodType common_data.LeaderboardPeriodType, scoreType string) (*common_data.LeaderboardData, error) {
	l, _ := s.GetLeaderboardByName(name)
	if l != nil {
		return l, apperrors.ErrLeaderboardExisted
	}
	return s.CreateLeaderboard(name, gameId, periodType, scoreType)
}

func (s *LeaderboardService) CreateLeaderboard(name, gameId string, periodType common_data.LeaderboardPeriodType, scoreType string) (*common_data.LeaderboardData, error) {
	leaderboardData := &common_data.LeaderboardData{
		Id:         s.newLeaderboardId(),
		Name:       name,
		GameId:     gameId,
		PeriodType: periodType,
		ScoreType:  scoreType,
		ResetTime:  GetResetTime(time.Now(), periodType),
		InitTime:   time.Now().Unix(),
		Status:     common_data.LeaderboardStatus_Active,
	}

	_, err := s.dataRepo.SaveOrUpdate(leaderboardData)
	if err != nil {
		return nil, err
	}
	s.leaderboards.Set(name, leaderboardData)
	s.processorService.GetProcessor(leaderboardData)

	return leaderboardData, nil
}

// UserScoreChanged 用户积分变化，接收积分变化(delta)，根据scoreType更新所有匹配的排行榜
func (s *LeaderboardService) UserScoreChanged(userId string, scoreDelta int64, scoreType string) (map[string]*common_data.LeaderboardRankData, error) {
	processors := s.processorService.GetProcessorsByScoreType(scoreType)

	after := make(map[string]*common_data.LeaderboardRankData)

	for _, p := range processors {
		//获取排行榜数据，这样是为了通过GetLeaderboardByName加锁
		l, err := s.GetLeaderboardByName(p.GetLeaderboardData().Name)
		if err != nil {
			continue
		}
		if l.Status == common_data.LeaderboardStatus_Reseting {
			//排行榜正在重置中，跳过
			continue
		}
		_, err = p.AddUserScore(userId, scoreDelta)
		if err != nil {
			return nil, err
		}
		rank, err := p.GetUserRank(userId)
		if err != nil {
			return nil, err
		}
		after[p.GetLeaderboardData().Name] = rank
	}

	return after, nil
}

// UserScoreUpdated  用户积分更新，接收新的积分最终值，根据scoreType更新所有匹配的排行榜
func (s *LeaderboardService) UserScoreUpdated(userId string, score int64, scoreType string) (map[string]*common_data.LeaderboardRankData, error) {
	processors := s.processorService.GetProcessorsByScoreType(scoreType)

	after := make(map[string]*common_data.LeaderboardRankData)

	for _, p := range processors {
		//获取排行榜数据，这样是为了通过GetLeaderboardByName加锁
		l, err := s.GetLeaderboardByName(p.GetLeaderboardData().Name)
		if err != nil {
			continue
		}
		if l.Status == common_data.LeaderboardStatus_Reseting {
			//排行榜正在重置中，跳过
			continue
		}

		err = p.SetUserScore(userId, score)
		if err != nil {
			return nil, err
		}
		rank, err := p.GetUserRank(userId)
		if err != nil {
			return nil, err
		}
		after[p.GetLeaderboardData().Name] = rank
	}
	return after, nil
}

// GetLeaderboardList 获取排行榜列表，返回排行榜前limit名的数据，如果userId!=nil，则同时返回userId在排行榜中的排名
func (s *LeaderboardService) GetLeaderboardList(userId, leaderboardName string, limit int32) ([]*common_data.LeaderboardRankData, error) {
	leaderboard, err := s.GetLeaderboardByName(leaderboardName)
	if err != nil {
		return nil, err
	}

	p := s.processorService.GetProcessor(leaderboard)
	if p == nil {
		return nil, apperrors.ErrLeaderboardProcessorNotExisted
	}

	rankData, err := p.GetTopN(int64(limit))
	if err != nil {
		return nil, err
	}

	if userId != "" {
		userRank, err := p.GetUserRank(userId)
		if err != nil {
			return nil, err
		}
		rankData = append(rankData, userRank)
	}

	return rankData, nil
}

func (s *LeaderboardService) scheduleCheckReset() {
	s.leaderboards.Range(func(key string, l *common_data.LeaderboardData) bool {
		go func() {
			if l.PeriodType == common_data.LeaderboardPeriod_Forever || l.ResetTime == 0 {
				return
			}
			if l.ResetTime < time.Now().Unix() {
				//排行榜需要重置
				l.Status = common_data.LeaderboardStatus_Reseting
				s.dataRepo.SaveOrUpdate(l)

				p := s.processorService.GetProcessor(l)
				err := p.Reset()
				if err != nil {
					log.Printf("reset leaderboard %s error: %v", l.Name, err)
					return
				}

				l.InitTime = time.Now().Unix()
				l.ResetTime = GetResetTime(time.Now(), l.PeriodType)
				l.Status = common_data.LeaderboardStatus_Active

				s.dataRepo.SaveOrUpdate(l)
			}
			return
		}()
		return true
	})

}
