//go:build wireinject
// +build wireinject

package main

import (
	"context"
	"firebase_bot/internal/repo"
	"firebase_bot/internal/service"
	"github.com/dashfun_web3/common/tools"
	"github.com/google/wire"
)

func InitApp(ctx context.Context) (*App, error) {
	wire.Build(NewApp, service.ProviderSet, repo.ProviderSet, tools.NewScheduler)
	return &App{}, nil
}
