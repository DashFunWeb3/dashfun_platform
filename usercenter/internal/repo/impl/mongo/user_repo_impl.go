package mongo

import (
	"context"
	"errors"
	"github.com/dashfun_web3/common/apperrors"
	mongo2 "github.com/dashfun_web3/common/repo/common/mongo"
	"github.com/dashfun_web3/common_data"
	"github.com/dashfun_web3/usercenter/internal/conf"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"log"
)

type UserRepoImpl struct {
	db *mongo.Database
	c  *mongo.Collection
}

func NewUserRepo() *UserRepoImpl {
	dao := &UserRepoImpl{
		db: mongo2.GetMongoDatabase(*conf.RC().MongoCfg),
	}
	dao.initDB()
	return dao
}

func (u *UserRepoImpl) initDB() {
	//create user collection
	c := u.db.Collection("user_data")
	u.c = c

	err := mongo2.CreateIndexes(c, []mongo2.IndexInfo{
		{
			FieldName: "from",
			Unique:    false,
			Sort:      1,
			IndexName: "index_from",
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}

func (u *UserRepoImpl) GetUserById(userId string) (*common_data.DashFunUser, error) {
	var ret *common_data.DashFunUser
	err := u.c.FindOne(context.TODO(), bson.M{"_id": userId}).Decode(&ret)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.ErrUserNotFound
		}
		return nil, err
	}
	return ret, nil
}

//func (u *UserRepoImpl) GetUserByChannelId(channelId string) (*common_data.DashFunUser, error) {
//	var ret *common_data.DashFunUser
//	err := u.c.FindOne(context.TODO(), bson.M{"channel_id": channelId}).Decode(&ret)
//	if errors.Is(err, mongo.ErrNoDocuments) {
//		return nil, apperrors.ErrUserNotFound
//	}
//	if err != nil {
//		return nil, err
//	}
//	return ret, nil
//}

func (u *UserRepoImpl) SaveOrUpdate(user *common_data.DashFunUser) (*common_data.DashFunUser, error) {
	update := bson.M{
		"$set": user,
	}
	opts := options.Update().SetUpsert(true)
	r, err := u.c.UpdateByID(context.TODO(), user.Id, update, opts)
	log.Printf("r:%+v", r)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *UserRepoImpl) GetUsersFrom(from common_data.DashFunUserFrom) ([]*common_data.DashFunUser, error) {
	filter := bson.M{"from": from}
	cursor, err := u.c.Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var users []*common_data.DashFunUser
	if err := cursor.All(context.TODO(), &users); err != nil {
		return nil, err
	}

	return users, nil
}
