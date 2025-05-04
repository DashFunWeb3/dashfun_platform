package mongo

import (
	"context"
	"firebase_bot/internal/conf"
	"firebase_bot/internal/data"
	mongo2 "github.com/dashfun_web3/common/repo/common/mongo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"log"
	"time"
)

type UserRepoImpl struct {
	db *mongo.Database
	c  *mongo.Collection
}

func NewUserRepo() *UserRepoImpl {
	dao := &UserRepoImpl{
		db: mongo2.GetMongoDatabase(*conf.LC().MongoCfg),
	}
	dao.initDB()
	return dao
}

func (u *UserRepoImpl) initDB() {
	//create user collection
	c := u.db.Collection("user_data")
	u.c = c

	indexModel := mongo.IndexModel{
		Keys:    bson.D{{"client_id", 1}, {"session_id", 1}},
		Options: options.Index().SetUnique(true),
	}

	_, err := c.Indexes().CreateOne(context.TODO(), indexModel)

	if err != nil {
		log.Fatal(err)
	}

	err = mongo2.CreateIndexes(c, []mongo2.IndexInfo{
		{
			FieldName: "batch_id",
			Unique:    false,
			Sort:      1,
			IndexName: "index_batch_id",
		},
		{
			FieldName: "status",
			Unique:    false,
			Sort:      1,
			IndexName: "index_status",
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}

func (u *UserRepoImpl) SaveOrUpdate(userData *data.User) (*data.User, error) {
	update := bson.M{
		"$set": userData,
	}
	opts := options.Update().SetUpsert(true)
	filter := bson.M{"client_id": userData.ClientId, "session_id": userData.SessionId}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := u.c.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		return nil, err
	}

	return userData, nil
}

func (u *UserRepoImpl) GetAllUsers(batchId string) ([]*data.User, error) {
	var users []*data.User
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := u.c.Find(ctx, bson.M{"batch_id": batchId})

	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}
