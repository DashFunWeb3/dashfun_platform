//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"context"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/usercenter/internal/repo"
	"github.com/dashfun_web3/usercenter/internal/server"
	"github.com/dashfun_web3/usercenter/internal/service"
	"github.com/google/wire"
)

func InitApp(ctx context.Context) (*App, error) {
	wire.Build(NewApp, service.ProviderSet, repo.ProviderSet, server.ProviderSet, tools.NewScheduler)
	return &App{}, nil
}
