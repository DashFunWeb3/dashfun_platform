package service

import (
	"context"
	"github.com/dashfun_web3/common_data"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"time"
)

type LeaderboardScoreProcessorPeriod struct {
	LeaderboardScoreProcessorBase
	periodType common_data.LeaderboardPeriodType
}

func NewLeaderboardScoreProcessorPeriod(periodType common_data.LeaderboardPeriodType) *LeaderboardScoreProcessorPeriod {
	return &LeaderboardScoreProcessorPeriod{
		periodType: periodType,
	}
}

func (l *LeaderboardScoreProcessorPeriod) SetUserScore(userId string, score int64) error {
	//将用户的分数存入redis
	rdb := l.RedisService.GetClient()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	key := l.LeaderboardKey()
	_, err := rdb.ZAdd(ctx, key, &redis.Z{
		Score:  float64(score),
		Member: userId,
	}).Result()

	if err != nil {
		zap.S().Errorw("redis ZAdd failed", "error", err.Error())
	}

	//将用户的分数存入数据库
	_, err = l.ScoreRepo.SaveOrUpdate(&common_data.LeaderboardScore{
		UserId:        userId,
		Score:         score,
		LeaderboardId: l.LeaderboardData.Id,
	})

	if err != nil {
		zap.S().Errorw("redis ZAdd failed", "error", err.Error())
	}

	return nil
}

func (l *LeaderboardScoreProcessorPeriod) AddUserScore(userId string, delta int64) (int64, error) {
	//将用户的分数存入redis
	rdb := l.RedisService.GetClient()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	key := l.LeaderboardKey()
	newScore, err := rdb.ZIncrBy(ctx, key, float64(delta), userId).Result()

	if err != nil {
		zap.S().Errorw("redis ZAdd failed", "error", err.Error())
		return 0, err
	}

	//将用户的分数存入数据库
	_, err = l.ScoreRepo.SaveOrUpdate(&common_data.LeaderboardScore{
		UserId:        userId,
		Score:         int64(newScore),
		LeaderboardId: l.LeaderboardData.Id,
	})

	if err != nil {
		zap.S().Errorw("save score failed", "error", err.Error())
	}

	return int64(newScore), nil
}

func (l *LeaderboardScoreProcessorPeriod) GetTopN(n int64) ([]*common_data.LeaderboardRankData, error) {
	rdb := l.RedisService.GetClient()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	leaderboardKey := l.LeaderboardKey()
	r, err := rdb.ZRevRangeWithScores(ctx, leaderboardKey, 0, int64(n-1)).Result()
	if err != nil {
		return nil, err
	}

	top := make([]*common_data.LeaderboardRankData, 0)

	for i, z := range r {
		uid := z.Member.(string)
		top = append(top, &common_data.LeaderboardRankData{
			UserId: uid,
			Rank:   int64(i + 1),
			Score:  int64(z.Score),
		})
	}

	return top, nil
}

func (l *LeaderboardScoreProcessorPeriod) GetUserRank(userId string) (*common_data.LeaderboardRankData, error) {
	rdb := l.RedisService.GetClient()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	leaderboardKey := l.LeaderboardKey()
	rank, err := rdb.ZRevRank(ctx, leaderboardKey, userId).Result()
	if err != nil {
		return nil, err
	}
	score, err := rdb.ZScore(ctx, leaderboardKey, userId).Result()
	if err != nil {
		return nil, err
	}
	return &common_data.LeaderboardRankData{
		UserId: userId,
		Rank:   rank + 1,
		Score:  int64(score),
	}, nil
}

func (l *LeaderboardScoreProcessorPeriod) Reset() error {

	if l.periodType == common_data.LeaderboardPeriod_Forever {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	key := l.LeaderboardKey()
	rdb := l.RedisService.GetClient()

	//① 提取前100名数据，备份到数据库
	r, err := rdb.ZRevRangeWithScores(ctx, key, 0, 99).Result()
	if err != nil {
		zap.S().Errorw("redis ZRemRangeByRank failed", "error", err.Error())
		return err
	}

	//②将前100名数据存入数据库
	histories := make([]*common_data.LeaderboardHistory, 0)
	t := time.Unix(l.GetLeaderboardData().InitTime, 0).Format("2006-01-02")
	for rank, z := range r {
		uid := z.Member.(string)
		ur := rank + 1
		score := int64(z.Score)

		histories = append(histories, &common_data.LeaderboardHistory{
			UserId:        uid,
			LeaderboardId: l.LeaderboardData.Id,
			Score:         score,
			Rank:          ur,
			StartTime:     t,
		})
	}
	err = l.HistoryRepo.SaveAll(histories)
	if err != nil {
		zap.S().Errorw("save history failed", "error", err.Error())
	}
	//③ 清除redis
	_, err = rdb.ZRemRangeByRank(ctx, key, 0, -1).Result()

	if err != nil {
		zap.S().Errorw("redis ZRemRangeByRank failed", "error", err.Error())
		return err
	}

	//④ 清除数据库
	err = l.ScoreRepo.ClearLeaderboardScore(l.LeaderboardData.Id)
	if err != nil {
		zap.S().Errorw("clear leaderboard score failed", "error", err.Error())
		return err
	}
	return nil
}
