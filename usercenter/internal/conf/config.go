package conf

import (
	"github.com/dashfun_web3/common/config"
	"github.com/dashfun_web3/usercenter/internal/common"
	"github.com/dashfun_web3/usercenter/internal/events"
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
		events.ConfigChangedEvents.Emit(events.ConfigChangedEvent{
			OldConfig: *oldCfg, NewConfig: *newCfg,
		})
	})
	if err != nil {
		return err
	}
	remoteConfig = *cfg
	return nil

	//remoteConfig = common.RemoteConfig{}
	//serverConfig := []constant.ServerConfig{{IpAddr: localConfig.NacosCfg.ServerAddr, Port: localConfig.NacosCfg.Port, GrpcPort: localConfig.NacosCfg.RpcPort}}
	//namespaceId := NacosNamespace()
	//clientConfig := constant.ClientConfig{NamespaceId: namespaceId}
	//
	//client, _ := clients.CreateConfigClient(map[string]interface{}{
	//	"serverConfigs": serverConfig,
	//	"clientConfig":  clientConfig,
	//})
	//
	//content, err := client.GetConfig(vo.ConfigParam{
	//	DataId: localConfig.NacosCfg.ConfigDataId,
	//	Group:  constant.DEFAULT_GROUP,
	//})
	//
	//if err != nil {
	//	return err
	//}
	//
	//err = config.LoadConfigFromBytes([]byte(content), []byte{}, &remoteConfig)
	//
	//if err != nil {
	//	return err
	//}
	//
	//err = client.ListenConfig(vo.ConfigParam{
	//	DataId: localConfig.NacosCfg.ConfigDataId,
	//	Group:  constant.DEFAULT_GROUP,
	//	OnChange: func(namespace, group, dataId, data string) {
	//		newCfg := new(common.RemoteConfig)
	//		err := config.LoadConfigFromBytes([]byte(data), []byte{}, newCfg)
	//		if err == nil {
	//			oldCfg := remoteConfig
	//			remoteConfig = *newCfg
	//			events.ConfigChangedEvents.Emit(events.ConfigChangedEvent{
	//				OldConfig: oldCfg, NewConfig: *newCfg,
	//			})
	//		}
	//	},
	//})
	//
	//if err != nil {
	//	return err
	//}
	//
	//return nil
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
