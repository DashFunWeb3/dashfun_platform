package repo

import (
	"github.com/dashfun_web3/usercenter/internal/repo/impl/mongo"
	"github.com/google/wire"
)

func NewUserRepo() UserRepo {
	r := mongo.NewUserRepo()
	return r
}

func NewUserChannelRepo() UserChannelRepo {
	r := mongo.NewUserChannelRepo()
	return r
}

func NewAccountRepo() AccountRepo {
	r := mongo.NewAccountRepo()
	return r
}

var ProviderSet = wire.NewSet(NewUserRepo, NewUserChannelRepo, NewAccountRepo)
