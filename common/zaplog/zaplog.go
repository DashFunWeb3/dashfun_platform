package zaplog

import (
	e "github.com/dashfun_web3/common/env"
	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"io"
	"os"
	"runtime"
	"time"
)

func SetupLog(logFileName string, env e.Env) (func(), error) {
	if logFileName == "" {
		logFileName = "app.log"
	}

	linkname := logFileName

	if runtime.GOOS == "windows" {
		linkname = ""
	}

	rotator, err := rotatelogs.New(
		logFileName+".%Y-%m-%d",
		rotatelogs.WithMaxAge(7*24*time.Hour),
		rotatelogs.WithRotationTime(24*time.Hour),
		rotatelogs.WithLinkName(linkname),
	)

	if err != nil {
		return nil, err
	}

	var logger *zap.Logger
	var zapcfg zap.Config
	var writer io.Writer
	if env == e.Dev {
		zapcfg = zap.NewDevelopmentConfig()
		writer = os.Stdout
	} else {
		zapcfg = zap.NewProductionConfig()
		writer = rotator
	}

	zapcfg.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05.000")
	encoder := zapcore.NewConsoleEncoder(zapcfg.EncoderConfig)
	core := zapcore.NewCore(encoder, zapcore.AddSync(writer), zapcore.DebugLevel)
	logger = zap.New(core, zap.AddCaller())

	zap.ReplaceGlobals(logger)

	return func() {
		logger.Sync()
	}, nil
}
