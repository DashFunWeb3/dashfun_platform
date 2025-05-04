package repo

import (
	"github.com/google/wire"
	"leaderboardcenter/internal/repo/impl/mongo"
)

func NewLeaderboardDataRepo() LeaderboardDataRepo {
	r := mongo.NewLeaderboardDataRepo()
	return r
}

func NewLeaderboardScoreRepo() LeaderboardScoreRepo {
	r := mongo.NewLeaderboardScoreRepo()
	return r
}

func NewLeaderboardHistoryRepo() LeaderboardHistoryRepo {
	r := mongo.NewLeaderboardHistoryRepo()
	return r
}

var ProviderSet = wire.NewSet(NewLeaderboardDataRepo, NewLeaderboardScoreRepo, NewLeaderboardHistoryRepo)
