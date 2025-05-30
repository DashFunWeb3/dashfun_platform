package service

import (
	"github.com/dashfun_web3/usercenter/internal/conf"
	"testing"
)

func TestPinPoint(t *testing.T) {
	// Initialize the PinPoint service
	conf.LoadConfig()
	pinpointService := &PinPointService{}
	err := pinpointService.SendVerifyCode("tt@nexgami.com", "F1C23d")
	if err != nil {
		t.Fatalf(err.Error())
	}
}
