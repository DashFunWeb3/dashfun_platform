//go:build wireinject
// +build wireinject

package main

import (
	"github.com/dashfun_web3/gamecenter/internal/server"
	"github.com/google/wire"
)

func InitApp() (*App, error) {
	wire.Build(NewApp, server.ProviderSet)
	return &App{}, nil
}
