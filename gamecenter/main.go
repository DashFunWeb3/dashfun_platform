// gamecenter is a game center service that provides a gRPC server for managing games and their related data.

package main

import (
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common/zaplog"
	"github.com/dashfun_web3/gamecenter/internal/conf"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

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

	zap.S().Info("DashFun GameCenter Started")

	app, err := InitApp()
	if err != nil {
		panic(err)
	}
	app.Run()

}

type App struct {
	grpcServer *grpc.Server
}

func (app *App) Run() {
	serverPort := conf.LC().GRpcCfg.ServePort
	tools.ServeGRpcAndRegisterToNacos(app.grpcServer, serverPort, *conf.LC().NacosCfg, 1.0, conf.NacosNamespace())

	select {}
}

func NewApp(grpcServer *grpc.Server) *App {
	return &App{grpcServer: grpcServer}
}
