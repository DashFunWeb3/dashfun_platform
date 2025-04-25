package mongo

import (
	"context"
	"github.com/dashfun_web3/common/repo/common"
	mongo2 "github.com/dashfun_web3/common/repo/common/mongo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"leaderboardcenter/internal/conf"
	"leaderboardcenter/internal/data"
	"log"
)

type LeaderboardDataRepoImpl struct {
	db *mongo.Database
	c  *mongo.Collection
}

func NewLeaderboardDataRepo() *LeaderboardDataRepoImpl {
	dao := &LeaderboardDataRepoImpl{
		db: mongo2.GetMongoDatabase(*conf.RC().MongoCfg),
	}
	dao.initDB()
	return dao
}

func (l *LeaderboardDataRepoImpl) initDB() {
	c := l.db.Collection("leaderboard_data")
	l.c = c

	err := mongo2.CreateIndexes(c, []mongo2.IndexInfo{
		{
			FieldName: "name",
			Unique:    false,
			Sort:      1,
			IndexName: "index_name",
		},
		{
			FieldName: "game_id",
			Unique:    false,
			Sort:      1,
			IndexName: "index_game_id",
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}

func (l *LeaderboardDataRepoImpl) GetAllLeaderboards() ([]*data.LeaderboardData, error) {
	var ret []*data.LeaderboardData
	cursor, err := l.c.Find(nil, nil)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(nil)
	if err := cursor.All(nil, &ret); err != nil {
		return nil, err
	}
	return ret, nil
}

func (l *LeaderboardDataRepoImpl) SaveOrUpdate(leaderboardData *data.LeaderboardData) (*data.LeaderboardData, error) {
	update := bson.M{
		"$set": leaderboardData,
	}
	opts := options.Update().SetUpsert(true)
	_, err := l.c.UpdateByID(context.TODO(), leaderboardData.Id, update, opts)
	if err != nil {
		return nil, err
	}

	return leaderboardData, nil
}

type LeaderboardScoreRepoImpl struct {
	db *mongo.Database
}

func NewLeaderboardScoreRepo() *LeaderboardScoreRepoImpl {
	dao := &LeaderboardScoreRepoImpl{
		db: mongo2.GetMongoDatabase(*conf.RC().MongoCfg),
	}
	return dao
}

// getScoreCollection 根据排行榜id，获取排行榜分数表
func (l *LeaderboardScoreRepoImpl) getScoreCollection(leaderboardId string) *mongo.Collection {
	return l.db.Collection("leaderboard_score_" + leaderboardId)
}

func (l *LeaderboardScoreRepoImpl) SaveOrUpdate(leaderboardScore *data.LeaderboardScore) (*data.LeaderboardScore, error) {
	update := bson.M{
		"$set": leaderboardScore,
	}
	opts := options.Update().SetUpsert(true)
	c := l.getScoreCollection(leaderboardScore.LeaderboardId)
	_, err := c.UpdateByID(context.TODO(), leaderboardScore.UserId, update, opts)
	if err != nil {
		return nil, err
	}

	return leaderboardScore, nil
}

func (l *LeaderboardScoreRepoImpl) GetLeaderboardScoreCursor(leaderboardId string, batchSize int32) (common.Cursor[data.LeaderboardScore], error) {
	c := l.getScoreCollection(leaderboardId)
	cursor, err := mongo2.NewMongoCursor[data.LeaderboardScore](c, &bson.D{}, batchSize)
	if err != nil {
		return nil, err
	}
	return cursor, nil
}
