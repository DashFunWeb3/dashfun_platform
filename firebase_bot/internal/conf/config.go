package conf

import (
	"github.com/dashfun_web3/common/config"
)

type AnalyticsConfig struct {
	AppName       string `yaml:"app_name"`
	AppVersion    string `yaml:"app_version"`
	LogUrl        bool   `yaml:"log_url"`
	Debug         bool   `yaml:"debug"`
	MeasurementID string `yaml:"measurement_id"`
}

type LocalConfig struct {
	EnvCfg    *config.EnvCfg      `yaml:"env_cfg"`
	LogFile   string              `yaml:"log_file"`
	FAConfig  *AnalyticsConfig    `yaml:"fa_config"`
	BotConfig *BotConfig          `yaml:"bot_config"`
	MongoCfg  *config.MongoConfig `yaml:"mongo_cfg"`
}

var localConfig LocalConfig

func loadLocalConfig() error {
	localConfig = LocalConfig{}
	return config.LoadConfigFromFile("./conf/config.yml", "./conf/secret.yml", &localConfig)
}

func LC() LocalConfig {
	return localConfig
}

func LoadConfig() error {
	if err := loadLocalConfig(); err != nil {
		return err
	}
	return nil
}
