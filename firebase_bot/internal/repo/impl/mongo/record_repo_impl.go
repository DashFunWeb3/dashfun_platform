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

type RecordRepoImpl struct {
	db *mongo.Database
	c  *mongo.Collection
}

func NewRecordRepo() *RecordRepoImpl {
	dao := &RecordRepoImpl{
		db: mongo2.GetMongoDatabase(*conf.LC().MongoCfg),
	}
	dao.initDB()
	return dao
}

func (r *RecordRepoImpl) initDB() {
	c := r.db.Collection("record_data")
	r.c = c
}

func (r *RecordRepoImpl) SaveOrUpdate(record *data.RecordSave) error {
	update := bson.M{
		"$set": record,
	}
	opts := options.Update().SetUpsert(true)
	filter := bson.M{"_id": record.BatchId}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := r.c.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		return err
	}

	return nil
}

func (r *RecordRepoImpl) GetRecord(batchId string) (*data.RecordSave, error) {
	var ret *data.RecordSave
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := r.c.FindOne(ctx, bson.M{"_id": batchId}).Decode(&ret)
	if err != nil {
		return nil, err
	}
	return ret, nil
}
