package conf

import (
	"github.com/dashfun_web3/common/config"
	"leaderboardcenter/internal/common"
	"strings"
)

var localConfig common.LocalConfig
var remoteConfig common.RemoteConfig

func LC() common.LocalConfig {
	return localConfig
}

func RC() common.RemoteConfig {
	return remoteConfig
}

func NacosNamespace() string {
	return strings.ToLower(string(LC().EnvCfg.Env))
}

func loadLocalConfig() error {
	localConfig = common.LocalConfig{}
	return config.LoadConfigFromFile("./conf/config.yml", "./conf/secret.yml", &localConfig)
}

func loadRemoteConfig() error {
	cfg, err := config.LoadRemoteConfig[common.RemoteConfig](localConfig.NacosCfg, NacosNamespace(), func(oldCfg, newCfg *common.RemoteConfig) {
		remoteConfig = *newCfg
		//events.ConfigChangedEvents.Emit(events.ConfigChangedEvent{
		//	OldConfig: *oldCfg, NewConfig: *newCfg,
		//})
	})
	if err != nil {
		return err
	}
	remoteConfig = *cfg
	return nil
}

func LoadConfig() error {
	err := loadLocalConfig()
	if err != nil {
		return err
	}
	err = loadRemoteConfig()
	if err != nil {
		return err
	}
	return nil
}
