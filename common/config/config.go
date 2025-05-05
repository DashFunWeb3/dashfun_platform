// Package config 配置文件加载通用方法
// 配置文件为yaml格式，支持secret.yml文件，secret.yml文件中的内容会替换掉config.yml中的${key}内容
// secret.yml文件为key-value格式，key为${key}中的key，value为替换的内容
package config

import (
	"errors"
	"github.com/dashfun_web3/common/env"
	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"gopkg.in/yaml.v3"
	"log"
	"os"
	"strings"
)

// MongoConfig 通用mongo配置
type MongoConfig struct {
	Source   string `yaml:"source"`
	Database string `yaml:"database"`
}

// RedisCfg 通用redis配置
type RedisCfg struct {
	Address  string `yaml:"address"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type NacosCfg struct {
	ServiceName  string `yaml:"service_name"`
	ConfigDataId string `yaml:"config_data_id"`
	ServerAddr   string `yaml:"server_addr"`
	Port         uint64 `yaml:"port"`
	RpcPort      uint64 `yaml:"rpc_port"`
}

type TelegramCfg struct {
	Token string `yaml:"token"`
}

type GRpcCfg struct {
	ServePort uint `yaml:"serve_port"`
}

type EnvCfg struct {
	Env env.Env `yaml:"env"`
}

func (e *EnvCfg) IsProd() bool {
	return e.Env == env.Prod
}

func (e *EnvCfg) IsDev() bool {
	return e.Env == env.Dev
}

func (e *EnvCfg) IsTest() bool {
	return e.Env == env.Test
}

func LoadConfigFromFile(confFile, secretFile string, conf interface{}) error {
	secretBytes := make([]byte, 0)
	if secretFile != "" {
		bytes, err := os.ReadFile(secretFile)
		if err != nil {
			log.Printf("secret.yml not found: %v\n", err)
		} else {
			secretBytes = bytes
		}
	}

	if confFile == "" {
		return errors.New("config file not found")
	}

	bytes, err := os.ReadFile(confFile)
	if err != nil {
		return err
	}

	return LoadConfigFromBytes(bytes, secretBytes, conf)
}

func LoadConfigFromBytes(confBytes, secretBytes []byte, conf interface{}) error {
	if confBytes == nil || len(confBytes) == 0 {
		return errors.New("config bytes is empty")
	}
	secrets := make(map[string]string)
	if len(secretBytes) > 0 {
		err := yaml.Unmarshal(secretBytes, &secrets)
		if err != nil {
			log.Fatalf("unmarshal secrets file error: %v\n", err)
		}
	}

	cfgStr := string(confBytes)

	for key, secret := range secrets {
		r := "${" + key + "}"
		cfgStr = strings.ReplaceAll(cfgStr, r, secret)
	}

	bytes := []byte(cfgStr)

	return yaml.Unmarshal(bytes, conf)
}

// LoadRemoteConfig 从Nacos配置中心加载配置，读入到cfg中
func LoadRemoteConfig[T interface{}](nacosCfg *NacosCfg, namespaceId string, onCfgChanged func(oldCfg, newCfg *T)) (*T, error) {
	serverConfig := []constant.ServerConfig{{IpAddr: nacosCfg.ServerAddr, Port: nacosCfg.Port, GrpcPort: nacosCfg.RpcPort}}
	clientConfig := constant.ClientConfig{NamespaceId: namespaceId}

	client, _ := clients.CreateConfigClient(map[string]interface{}{
		"serverConfigs": serverConfig,
		"clientConfig":  clientConfig,
	})

	content, err := client.GetConfig(vo.ConfigParam{
		DataId: nacosCfg.ConfigDataId,
		Group:  constant.DEFAULT_GROUP,
	})

	if err != nil {
		return nil, err
	}

	cfg := new(T)

	err = LoadConfigFromBytes([]byte(content), []byte{}, &cfg)

	if err != nil {
		return nil, err
	}

	err = client.ListenConfig(vo.ConfigParam{
		DataId: nacosCfg.ConfigDataId,
		Group:  constant.DEFAULT_GROUP,
		OnChange: func(namespace, group, dataId, data string) {
			newCfg := new(T)
			err := LoadConfigFromBytes([]byte(data), []byte{}, &newCfg)
			if err == nil {
				onCfgChanged(cfg, newCfg)
			}
		},
	})

	if err != nil {
		return nil, err
	}

	return cfg, nil
}
