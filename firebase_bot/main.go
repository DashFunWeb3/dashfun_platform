package main

import (
	"context"
	"firebase_bot/internal/conf"
	"firebase_bot/internal/service"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common/zaplog"
	"go.uber.org/zap"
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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	app, err := InitApp(ctx)
	if err != nil {
		panic(err)
	}
	tools.RunWithSignal(ctx, cancel, app.Run)

}

type App struct {
	userService     *service.UserService
	recordService   *service.RecordService
	firebaseService *service.FirebaseService
	reportService   *service.ReportService
}

func NewApp(userService *service.UserService, recordService *service.RecordService, firebaseService *service.FirebaseService, reportService *service.ReportService) *App {
	return &App{
		userService:     userService,
		recordService:   recordService,
		firebaseService: firebaseService,
		reportService:   reportService,
	}
}

func (a *App) Run(ctx context.Context) {
	a.reportService.Run()
	a.userService.Run()
	a.firebaseService.Run()
	a.recordService.Run()

	for {
		select {
		case <-ctx.Done():
			zap.S().Info("App is shutting down...")
			return
		}
	}
	// Wait for termination signal
}
