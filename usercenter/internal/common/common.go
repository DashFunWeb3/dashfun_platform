package common

import (
	"github.com/dashfun_web3/common/config"
)

type AwsPinPoint struct {
	KeyId  string `yaml:"key_id"`
	Secret string `yaml:"secret"`
}
type RemoteConfig struct {
	MongoCfg    *config.MongoConfig `yaml:"mongo_cfg"`
	RedisCfg    *config.RedisCfg    `yaml:"redis_cfg"`
	TelegramCfg *config.TelegramCfg `yaml:"telegram_cfg"`
	TokenSecret string              `yaml:"token_secret"` // 登陆token加密秘钥
}

type LocalConfig struct {
	EnvCfg    *config.EnvCfg   `yaml:"env_cfg"`
	LogFile   string           `yaml:"log_file"`
	GRpcCfg   *config.GRpcCfg  `yaml:"grpc_cfg"`
	ServiceIp string           `yaml:"service_ip"` //本机ip
	NacosCfg  *config.NacosCfg `yaml:"nacos_cfg"`
	PinPoint  *AwsPinPoint     `yaml:"aws_pinpoint"`
}
