package mongo

import (
	"context"
	"github.com/dashfun_web3/common/repo/common"
	mongo2 "github.com/dashfun_web3/common/repo/common/mongo"
	"github.com/dashfun_web3/common_data"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"leaderboardcenter/internal/conf"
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

func (l *LeaderboardDataRepoImpl) GetAllLeaderboards() ([]*common_data.LeaderboardData, error) {
	var ret []*common_data.LeaderboardData
	cursor, err := l.c.Find(context.TODO(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	if err := cursor.All(context.TODO(), &ret); err != nil {
		return nil, err
	}
	return ret, nil
}

func (l *LeaderboardDataRepoImpl) SaveOrUpdate(leaderboardData *common_data.LeaderboardData) (*common_data.LeaderboardData, error) {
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

func (l *LeaderboardScoreRepoImpl) SaveOrUpdate(leaderboardScore *common_data.LeaderboardScore) (*common_data.LeaderboardScore, error) {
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

func (l *LeaderboardScoreRepoImpl) GetLeaderboardScoreCursor(leaderboardId string, batchSize int32) (common.Cursor[common_data.LeaderboardScore], error) {
	c := l.getScoreCollection(leaderboardId)
	cursor, err := mongo2.NewMongoCursor[common_data.LeaderboardScore](c, &bson.D{}, batchSize)
	if err != nil {
		return nil, err
	}
	return cursor, nil
}

func (l *LeaderboardScoreRepoImpl) ClearLeaderboardScore(leaderboardId string) error {
	c := l.getScoreCollection(leaderboardId)
	_, err := c.DeleteMany(context.TODO(), bson.M{})
	if err != nil {
		return err
	}
	return nil
}

type LeaderboardHistoryRepoImpl struct {
	db *mongo.Database
	c  *mongo.Collection
}

func NewLeaderboardHistoryRepo() *LeaderboardHistoryRepoImpl {
	dao := &LeaderboardHistoryRepoImpl{
		db: mongo2.GetMongoDatabase(*conf.RC().MongoCfg),
	}
	dao.initDB()
	return dao
}

func (l *LeaderboardHistoryRepoImpl) Save(leaderboardHistory *common_data.LeaderboardHistory) error {
	_, err := l.c.InsertOne(context.TODO(), leaderboardHistory)
	return err
}

func (l *LeaderboardHistoryRepoImpl) SaveAll(leaderboardHistories []*common_data.LeaderboardHistory) error {
	opt := options.InsertMany().SetOrdered(false)
	docs := make([]interface{}, len(leaderboardHistories))
	for i, v := range leaderboardHistories {
		docs[i] = v
	}
	_, err := l.c.InsertMany(context.TODO(), docs, opt)
	return err
}

func (l *LeaderboardHistoryRepoImpl) GetLeaderboardHistory(leaderboardId string, startTime string) ([]*common_data.LeaderboardHistory, error) {
	cursor, err := l.c.Find(context.TODO(), bson.M{
		"leaderboard_id": leaderboardId,
		"start_time":     startTime,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var ret []*common_data.LeaderboardHistory
	if err := cursor.All(context.TODO(), &ret); err != nil {
		return nil, err
	}
	return ret, nil
}

func (l *LeaderboardHistoryRepoImpl) initDB() {
	c := l.db.Collection("leaderboard_history")
	l.c = c

	err := mongo2.CreateIndexes(c, []mongo2.IndexInfo{
		{
			FieldName: "leaderboard_id",
			Unique:    false,
			Sort:      1,
			IndexName: "index_leaderboard_id",
		},
		{
			FieldName: "start_time",
			Unique:    false,
			Sort:      1,
			IndexName: "index_start_time",
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}
