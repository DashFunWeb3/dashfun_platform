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
	EnvCfg       *config.EnvCfg      `yaml:"env_cfg"`
	LogFile      string              `yaml:"log_file"`
	FAConfig     *AnalyticsConfig    `yaml:"fa_config"`
	BotConfig    *BotConfig          `yaml:"bot_config"`
	ReportConfig *ReportConfig       `yaml:"report_config"`
	MongoCfg     *config.MongoConfig `yaml:"mongo_cfg"`
}

type ReportMode string

const (
	ReportModeClient ReportMode = "Client"
	ReportModeServer ReportMode = "Server"
	ReportModeBoth   ReportMode = "Both"
)

type ReportConfig struct {
	ServerPort  int        `yaml:"server_port"`
	ReportUrl   string     `yaml:"report_url"`
	ClientKey   string     `yaml:"client_key"`
	Mode        ReportMode `yaml:"mode"`
	IpWhitelist []string   `yaml:"ip_whitelist"`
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
