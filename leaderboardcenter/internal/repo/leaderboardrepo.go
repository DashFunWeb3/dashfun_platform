package repo

import (
	"github.com/dashfun_web3/common/repo/common"
	"leaderboardcenter/internal/data"
)

type LeaderboardDataRepo interface {
	GetAllLeaderboards() ([]*data.LeaderboardData, error) // GetAllLeaderboards 获取所有排行榜
	SaveOrUpdate(leaderboardData *data.LeaderboardData) (*data.LeaderboardData, error)
}

type LeaderboardScoreRepo interface {
	SaveOrUpdate(leaderboardScore *data.LeaderboardScore) (*data.LeaderboardScore, error)
	GetLeaderboardScoreCursor(leaderboardId string, batchSize int32) (common.Cursor[data.LeaderboardScore], error) // GetLeaderboardScoreCursor 获取排行榜分数游标
}
