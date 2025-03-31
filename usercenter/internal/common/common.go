package common

import (
	"github.com/dashfun_web3/common/config"
)

type RemoteConfig struct {
	MongoCfg    *config.MongoConfig `yaml:"mongo_cfg"`
	RedisCfg    *config.RedisCfg    `yaml:"redis_cfg"`
	TelegramCfg *config.TelegramCfg `yaml:"telegram_cfg"`
}

type LocalConfig struct {
	EnvCfg    *config.EnvCfg   `yaml:"env_cfg"`
	LogFile   string           `yaml:"log_file"`
	GRpcCfg   *config.GRpcCfg  `yaml:"grpc_cfg"`
	ServiceIp string           `yaml:"service_ip"` //本机ip
	NacosCfg  *config.NacosCfg `yaml:"nacos_cfg"`
}
