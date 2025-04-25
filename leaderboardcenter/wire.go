//go:build wireinject
// +build wireinject

package main

import (
	"context"
	"github.com/google/wire"
	"leaderboardcenter/internal/server"
)

func InitApp(ctx context.Context) (*App, error) {
	wire.Build(NewApp, server.NewGrpcServer)
	return &App{}, nil
}
