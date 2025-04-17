package main

import (
	"context"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common/zaplog"
	"github.com/dashfun_web3/usercenter/internal/conf"
	"github.com/dashfun_web3/usercenter/internal/third_part/telegram"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type App struct {
	grpcServer *grpc.Server
}

func (app *App) Run(ctx context.Context) {
	serverPort := conf.LC().GRpcCfg.ServePort
	telegram.Get()
	_, unreg := tools.ServeGRpcAndRegisterToNacos(app.grpcServer, serverPort, *conf.LC().NacosCfg, 1.0, conf.NacosNamespace())
	//app.startGrpcServer(int(serverPort))
	//app.registerToNacos(int(serverPort))
	for {
		select {
		case <-ctx.Done():
			zap.S().Info("App is shutting down...")
			if unreg != nil {
				unreg()
			}
			return
		}
	}
}

//func (app *App) startGrpcServer(grpcPort int) {
//	// start grpc server
//	go func() {
//		lis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcPort))
//		if err != nil {
//			log.Panicf("failed to listen: %v\n", err)
//		}
//
//		if grpcPort == 0 {
//			grpcPort = lis.Addr().(*net.TCPAddr).Port
//		}
//
//		zap.S().Info("start grpc server on port: ", grpcPort)
//		err = app.grpcServer.Serve(lis)
//		if err != nil {
//			log.Panicf("failed to start grpc server: %v\n", err)
//		}
//	}()
//}
//
//func (app *App) registerToNacos(grpcPort int) {
//	serverConfig := []constant.ServerConfig{{
//		IpAddr: conf.LC().NacosCfg.ServerAddr, Port: conf.LC().NacosCfg.Port,
//	}}
//
//	clientConfig := constant.ClientConfig{
//		NamespaceId: conf.NacosNamespace(),
//		TimeoutMs:   5000,
//	}
//
//	namingClient, err := clients.CreateNamingClient(map[string]interface{}{
//		"serverConfigs": serverConfig,
//		"clientConfig":  clientConfig,
//	})
//	if err != nil {
//		log.Panicf("create Nacos naming client error: %v\n", err)
//	}
//
//	serviceName := conf.LC().NacosCfg.ServiceName + ".service"
//
//	_, err = namingClient.RegisterInstance(vo.RegisterInstanceParam{
//		Ip:          conf.LC().ServiceIp,
//		Port:        uint64(grpcPort),
//		ServiceName: serviceName,
//		Healthy:     true, //健康状态,Nacos 服务端会将它加入负载均衡列表。
//		Enable:      true, //是否启用该实例（是否接受流量）
//		Weight:      1.0,  // 权重：1.0（默认）
//		Ephemeral:   true, // 默认true，注册的是 临时节点，断开连接（如程序退出、服务崩了）会自动从 Nacos 注销
//	})
//
//	if err != nil {
//		log.Panicf("register to Nacos error: %v\n", err)
//	} else {
//		zap.S().Info("register to Nacos success")
//	}
//}
//
//func (app *App) getInstances() {
//	serverConfigs := []constant.ServerConfig{{
//		IpAddr: conf.LC().NacosCfg.ServerAddr, Port: conf.LC().NacosCfg.Port,
//	}}
//
//	clientConfig := constant.ClientConfig{
//		NamespaceId: conf.NacosNamespace(),
//		TimeoutMs:   5000,
//	}
//	client, err := clients.CreateNamingClient(map[string]interface{}{
//		"serverConfigs": serverConfigs,
//		"clientConfig":  clientConfig,
//	})
//
//	if err != nil {
//		log.Panicf("create Nacos naming client error: %v\n", err)
//	}
//
//	instances, err := client.SelectAllInstances(vo.SelectAllInstancesParam{
//		ServiceName: "user_center.service",
//	})
//
//	if err != nil {
//		log.Panicf("get instances error: %v\n", err)
//	}
//
//	zap.S().Infow("get instances success", "instances", instances)
//
//	//test grpc
//	conn, err := grpc.NewClient(fmt.Sprintf("%s:%d", instances[0].Ip, instances[0].Port), grpc.WithTransportCredentials(insecure.NewCredentials()))
//	if err != nil {
//		log.Panicf("grpc dial error: %v\n", err)
//	}
//
//	grpcClient := v1.NewUserServiceClient(conn)
//	ctx := server.NewAuthDataOutgoingContext("tma", "query_id=AAGdRiMDAQAAAJ1GIwP8XZGl&user=%7B%22id%22%3A9996102786%2C%22first_name%22%3A%22Test%22%2C%22last_name%22%3A%22bb89%22%2C%22username%22%3A%22Test-bb89%22%2C%22language_code%22%3A%22en%22%2C%22allows_write_to_pm%22%3Atrue%2C%22photo_url%22%3A%22https%3A%5C%2F%5C%2Fa-ttgme.stel.com%5C%2Fi%5C%2Fuserpic%5C%2F320%5C%2F_UkdJAKrHgrVAVEg7reGeAtTtgNXStMmUSPq3W9C5WL6VBIe1b9bpZa5VRORCYWK.svg%22%7D&auth_date=1739304257&signature=jBwBAZTVg4EBllIS2sCgLyn-QjIWqi5pFGCzEvsM6kjGnarRYNX8UUrYzv77cY0GM3TwMTya3fpwMWgLu4YxDQ&hash=2e3cb51c74b3ebbc85fcc8d1010234e86c272f543cc0e3002a8b743824029e40")
//	resp, err := grpcClient.Login(ctx, &v1.LoginRequest{
//		ReferrerId: "",
//	})
//
//	grpcClient.HeartBeat(ctx, &emptypb.Empty{})
//
//	if err != nil {
//		log.Panicf("grpc call error: %v\n", err)
//	}
//	zap.S().Infow("grpc call success", "resp", resp)
//}

func NewApp(grpcServer *grpc.Server) *App {
	return &App{grpcServer: grpcServer}
}

func main() {
	err := conf.LoadConfig()
	if err != nil {
		panic(err)
	}

	// setup log
	clean, err := zaplog.SetupLog(conf.LC().LogFile, conf.LC().EnvCfg.Env)
	if err != nil {
		panic(err)
	}
	defer clean()

	zap.S().Info("DashFun UserCenter Started")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	app, err := InitApp(ctx)
	if err != nil {
		panic(err)
	}
	tools.RunWithSignal(ctx, cancel, app.Run)
}
