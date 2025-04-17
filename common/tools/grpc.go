package tools

import (
	"fmt"
	"github.com/dashfun_web3/common/config"
	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"google.golang.org/grpc"
	"log"
	"net"
)

// ServeGRpcAndRegisterToNacos 创建一个grpc服务并注册到nacos，如果servePort==0则随机选择端口，返回上报给nacos的ip和端口，如果出现错误会panic
func ServeGRpcAndRegisterToNacos(server *grpc.Server, servePort uint, nacosCfg config.NacosCfg, weight float64, nacosNamespace string) (*net.TCPAddr, func()) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", servePort))
	if err != nil {
		log.Printf("failed to listen: %v\n", err)
		panic(err)
	}
	grpcPort := lis.Addr().(*net.TCPAddr).Port
	serveIp := GetRealIP()

	// start grpc server
	go func() {
		err = server.Serve(lis)
		if err != nil {
			panic(err)
		}
	}()

	//register to nacos
	unreg, err := registerToNacos(serveIp, grpcPort, nacosCfg, weight, nacosNamespace)
	if err != nil {
		panic(err)
	}

	log.Printf("start grpc server on port: %d\n", grpcPort)
	log.Printf("register grpc server to nacos: [%s]%s-%s:%d\n", nacosNamespace, nacosCfg.ServiceName+".service", serveIp, grpcPort)

	return &net.TCPAddr{
		IP:   net.ParseIP(serveIp),
		Port: grpcPort,
	}, unreg
}

func registerToNacos(serveIp string, grpcPort int, nacosCfg config.NacosCfg, weight float64, nacosNamespace string) (func(), error) {
	serverConfig := []constant.ServerConfig{{
		IpAddr: nacosCfg.ServerAddr, Port: nacosCfg.Port,
	}}

	clientConfig := constant.ClientConfig{
		NamespaceId: nacosNamespace,
		TimeoutMs:   5000,
	}

	namingClient, err := clients.CreateNamingClient(map[string]interface{}{
		"serverConfigs": serverConfig,
		"clientConfig":  clientConfig,
	})
	if err != nil {
		log.Printf("create Nacos naming client error: %v\n", err)
		return nil, err
	}

	serviceName := nacosCfg.ServiceName + ".service"

	_, err = namingClient.RegisterInstance(vo.RegisterInstanceParam{
		Ip:          serveIp,
		Port:        uint64(grpcPort),
		ServiceName: serviceName,
		Healthy:     true,   //健康状态,Nacos 服务端会将它加入负载均衡列表。
		Enable:      true,   //是否启用该实例（是否接受流量）
		Weight:      weight, // 权重：1.0（默认）
		Ephemeral:   true,   // 默认true，注册的是 临时节点，断开连接（如程序退出、服务崩了）会自动从 Nacos 注销
	})

	if err != nil {
		return nil, err
	}

	unreg := func() {
		namingClient.DeregisterInstance(vo.DeregisterInstanceParam{
			Ip:          serveIp,
			Port:        uint64(grpcPort),
			ServiceName: serviceName,
		})
	}

	return unreg, nil
}
