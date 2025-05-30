package service

import (
	"github.com/dashfun_web3/common/tools"
	"golang.org/x/net/context"
	"testing"
)

func TestVerifyCode(t *testing.T) {
	verifyCodeService := NewVerifyCodeService(tools.NewScheduler(context.TODO()))
	for i := 0; i < 10; i++ {
		code := verifyCodeService.makeVerifyCode()
		t.Logf("verify code: %s", code)
	}

}
