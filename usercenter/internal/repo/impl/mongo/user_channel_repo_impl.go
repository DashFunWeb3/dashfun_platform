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

type UserChannelRepoImpl struct {
	db *mongo.Database
	c  *mongo.Collection
}

func NewUserChannelRepo() *UserChannelRepoImpl {
	impl := &UserChannelRepoImpl{
		db: mongo2.GetMongoDatabase(*conf.RC().MongoCfg),
	}
	impl.initDB()
	return impl
}

func (u *UserChannelRepoImpl) initDB() {
	c := u.db.Collection("user_channel_data")
	u.c = c

	err := mongo2.CreateIndexes(c, []mongo2.IndexInfo{
		{
			FieldName: "channel_id",
			Unique:    true,
			Sort:      1,
			IndexName: "index_channel_id",
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}

func (u *UserChannelRepoImpl) GetByChannelId(channelId string) (*common_data.DashFunChannelInfo, error) {
	var ret *common_data.DashFunChannelInfo
	err := u.c.FindOne(context.TODO(), bson.M{"channel_id": channelId}).Decode(&ret)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperrors.ErrChannelInfoNotFound
	}
	if err != nil {
		return nil, err
	}
	return ret, nil
}

func (u *UserChannelRepoImpl) GetUserAllChannelInfo(userId string) ([]*common_data.DashFunChannelInfo, error) {
	cursor, err := u.c.Find(context.TODO(), bson.M{"id": userId})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var ret []*common_data.DashFunChannelInfo

	err = cursor.All(context.Background(), &ret)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

func (u *UserChannelRepoImpl) SaveOrUpdate(channelInfo *common_data.DashFunChannelInfo) (*common_data.DashFunChannelInfo, error) {
	update := bson.M{
		"$set": channelInfo,
	}
	opts := options.Update().SetUpsert(true)
	r, err := u.c.UpdateByID(context.TODO(), channelInfo.Id, update, opts)
	log.Printf("r:%+v", r)
	if err != nil {
		return nil, err
	}

	return channelInfo, nil
}
