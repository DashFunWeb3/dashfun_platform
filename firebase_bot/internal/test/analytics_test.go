package test

import (
	"context"
	"firebase_bot/internal/conf"
	"firebase_bot/internal/firebase"
	"firebase_bot/internal/service"
	"github.com/dashfun_web3/common/snowflake"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common_data"
	"testing"
)

func TestFirebase(t *testing.T) {
	err := conf.LoadConfig()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}
	scheduler := tools.NewScheduler(context.TODO())
	recordService := service.NewRecordService(scheduler, nil)
	userService := service.NewUserService(scheduler, nil, service.NewUAMgr(), recordService)

	u := userService.NewUser()
	cfg := conf.LC().FAConfig
	cfg.Debug = true
	cfg.LogUrl = true
	fu := firebase.NewFirebaseUser(u, cfg, true)

	fu.LoginReport()
	w := snowflake.Must(snowflake.GetWorker(common_data.WorkerRechargeId))
	txId := "tx" + w.NextStrId()

	fu.PaymentReport("test_1", "100 Diamonds", "Diamond", "DashFun", txId, 199)

	if err != nil {
		t.Fatalf("Failed to create Firebase Analytics: %v", err)
	}

}
