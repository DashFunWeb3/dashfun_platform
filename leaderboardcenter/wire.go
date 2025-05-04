//go:build wireinject
// +build wireinject

package main

import (
	"context"
	"github.com/dashfun_web3/common/tools"
	"github.com/google/wire"
	"leaderboardcenter/internal/repo"
	"leaderboardcenter/internal/server"
	"leaderboardcenter/internal/service"
)

func InitApp(ctx context.Context) (*App, error) {
	wire.Build(NewApp, service.ProviderSet, repo.ProviderSet, server.ProviderSet, tools.NewScheduler)
	return &App{}, nil
}
