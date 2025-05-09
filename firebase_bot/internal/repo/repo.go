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

func NewReportRepo() ReportRepo {
	return mongo.NewReportRepo()
}

var ProviderSet = wire.NewSet(NewReportRepo, NewUserRepo, NewRecordRepo)
