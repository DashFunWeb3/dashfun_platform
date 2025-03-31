package common

import (
	"github.com/dashfun_web3/common/config"
)

type RemoteConfig struct {
	MongoCfg *config.MongoConfig `yaml:"mongo_cfg"`
	RedisCfg *config.RedisCfg    `yaml:"redis_cfg"`
}

type LocalConfig struct {
	EnvCfg   *config.EnvCfg   `yaml:"env_cfg"`
	LogFile  string           `yaml:"log_file"`
	GRpcCfg  *config.GRpcCfg  `yaml:"grpc_cfg"`
	NacosCfg *config.NacosCfg `yaml:"nacos_cfg"`
}
