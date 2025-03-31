package service

import (
	"github.com/dashfun_web3/gamecenter/internal/repo/impl/mongo"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(NewGameService, mongo.NewGameRepo)
