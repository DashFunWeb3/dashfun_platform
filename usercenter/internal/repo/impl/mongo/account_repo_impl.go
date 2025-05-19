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

type AccountRepoImpl struct {
	db *mongo.Database
	c  *mongo.Collection
}

func NewAccountRepo() *AccountRepoImpl {
	dao := &AccountRepoImpl{
		db: mongo2.GetMongoDatabase(*conf.RC().MongoCfg),
	}
	dao.initDB()
	return dao
}

func (a *AccountRepoImpl) initDB() {
	c := a.db.Collection("account_data")
	a.c = c

	err := mongo2.CreateIndexes(c, []mongo2.IndexInfo{
		{
			FieldName: "username",
			Unique:    true,
			Sort:      1,
			IndexName: "index_username",
		},
		{
			FieldName: "status",
			Unique:    false,
			Sort:      1,
			IndexName: "index_status",
		},
		{
			FieldName: "type",
			Unique:    false,
			Sort:      1,
			IndexName: "index_type",
		},
	})

	if err != nil {
		panic(err)
	}
}

func (a *AccountRepoImpl) GetAccountById(accountId string) (*common_data.DashFunAccount, error) {
	var ret *common_data.DashFunAccount
	err := a.c.FindOne(context.TODO(), bson.M{"_id": accountId}).Decode(&ret)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.ErrAccountNotFound
		}
		return nil, err
	}
	return ret, nil
}

func (a *AccountRepoImpl) GetAccountByName(accountName string) (*common_data.DashFunAccount, error) {
	var ret *common_data.DashFunAccount
	err := a.c.FindOne(context.TODO(), bson.M{"username": accountName}).Decode(&ret)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.ErrAccountNotFound
		}
		return nil, err
	}
	return ret, nil
}

func (a *AccountRepoImpl) SaveOrUpdate(account *common_data.DashFunAccount) (*common_data.DashFunAccount, error) {
	update := bson.M{
		"$set": account,
	}
	opts := options.Update().SetUpsert(true)
	r, err := a.c.UpdateByID(context.TODO(), account.Id, update, opts)
	log.Printf("r:%+v", r)
	if err != nil {
		return nil, err
	}

	return account, nil
}
