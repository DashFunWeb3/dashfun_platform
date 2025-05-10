package mongo

import (
	"context"
	"firebase_bot/internal/conf"
	"firebase_bot/internal/data"
	mongo2 "github.com/dashfun_web3/common/repo/common/mongo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

type ReportRepoImpl struct {
	db *mongo.Database
	c  *mongo.Collection
}

func NewReportRepo() *ReportRepoImpl {
	dao := &ReportRepoImpl{
		db: mongo2.GetMongoDatabase(*conf.LC().MongoCfg),
	}
	dao.initDB()
	return dao
}

func (r *ReportRepoImpl) initDB() {
	c := r.db.Collection("report_data")
	r.c = c
}

func (r *ReportRepoImpl) SaveOrUpdate(record *data.BotReportData) error {
	update := bson.M{
		"$set": record,
	}
	opts := options.Update().SetUpsert(true)
	filter := bson.M{"_id": record.BotId}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := r.c.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		return err
	}

	return nil
}

func (r *ReportRepoImpl) GetAllRecords() ([]*data.BotReportData, error) {
	var ret []*data.BotReportData
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cursor, err := r.c.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	if err := cursor.All(ctx, &ret); err != nil {
		return nil, err
	}
	return ret, nil
}
