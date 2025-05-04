package repo

import (
	"github.com/dashfun_web3/common/repo/common"
	"github.com/dashfun_web3/common_data"
)

type LeaderboardDataRepo interface {
	GetAllLeaderboards() ([]*common_data.LeaderboardData, error) // GetAllLeaderboards 获取所有排行榜
	SaveOrUpdate(leaderboardData *common_data.LeaderboardData) (*common_data.LeaderboardData, error)
}

type LeaderboardScoreRepo interface {
	SaveOrUpdate(leaderboardScore *common_data.LeaderboardScore) (*common_data.LeaderboardScore, error)
	GetLeaderboardScoreCursor(leaderboardId string, batchSize int32) (common.Cursor[common_data.LeaderboardScore], error) // GetLeaderboardScoreCursor 获取排行榜分数游标
	ClearLeaderboardScore(leaderboardId string) error                                                                     // ClearLeaderboardScore 清除排行榜分数
}

type LeaderboardHistoryRepo interface {
	Save(leaderboardHistory *common_data.LeaderboardHistory) error
	SaveAll(leaderboardHistories []*common_data.LeaderboardHistory) error
	GetLeaderboardHistory(leaderboardId string, startTime string) ([]*common_data.LeaderboardHistory, error) // GetLeaderboardHistory 获取排行榜历史数据
}
