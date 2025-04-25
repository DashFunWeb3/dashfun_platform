package main

import (
	"context"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common/zaplog"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"leaderboardcenter/internal/conf"
)

type App struct {
	grpcServer *grpc.Server
}

func (app *App) Run(ctx context.Context) {
	serverPort := conf.LC().GRpcCfg.ServePort
	_, unreg := tools.ServeGRpcAndRegisterToNacos(app.grpcServer, serverPort, *conf.LC().NacosCfg, 1.0, conf.NacosNamespace())

	for {
		select {
		case <-ctx.Done():
			zap.S().Info("App is shutting down...")
			if unreg != nil {
				unreg()
			}
			return
		}
	}
}

func NewApp(grpcServer *grpc.Server) *App {
	return &App{grpcServer: grpcServer}
}

func main() {
	err := conf.LoadConfig()
	if err != nil {
		panic(err)
	}

	// setup log
	clean, err := zaplog.SetupLog(conf.LC().LogFile, conf.LC().EnvCfg.Env)
	if err != nil {
		panic(err)
	}
	defer clean()

	zap.S().Info("DashFun Leaderboard Center Started")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	app, err := InitApp(ctx)
	if err != nil {
		panic(err)
	}
	tools.RunWithSignal(ctx, cancel, app.Run)
}
