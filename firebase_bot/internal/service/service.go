package service

import (
	"firebase_bot/internal/bot"
	"firebase_bot/internal/conf"
	"github.com/google/wire"
)

func NewUAMgr() *bot.UAMgr {
	return bot.NewUAMgr(conf.LC().BotConfig.Platforms)
}

var ProviderSet = wire.NewSet(NewUserService, NewRecordService, NewFirebaseService, NewUAMgr, NewReportService)
