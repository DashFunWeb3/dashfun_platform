package repo

import (
	"firebase_bot/internal/repo/impl/mongo"
	"github.com/google/wire"
)

func NewUserRepo() UserRepo {
	return mongo.NewUserRepo()
}

func NewRecordRepo() RecordRepo {
	return mongo.NewRecordRepo()
}

var ProviderSet = wire.NewSet(NewUserRepo, NewRecordRepo)
