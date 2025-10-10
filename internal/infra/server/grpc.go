package server

import (
	"context"
	"errors"
	"learn_grpc/internal/app/service"
	gw "learn_grpc/proto/gen/proto" // 替换为您自己的模块路径
	"log"
	"net"

	"go.uber.org/fx"
	"google.golang.org/grpc"
)

const GrpcPort = ":8081"

type Server struct {
	hsvc *service.HelloService
}

func NewServer() *Server {
	return &Server{
		hsvc: &service.HelloService{},
	}
}

func RegisterServer(s *grpc.Server, server *Server) {
	gw.RegisterGreeterServer(s, server.hsvc)
}

// ServerOut 结构体用于向其他模块提供依赖
type ServerOut struct {
	fx.Out

	// 暴露 gRPC HelloService 实例
	GRPCServer *grpc.Server
	// 暴露 gRPC HelloService 的地址，供 Gateway 模块 Dial 使用
	GRPCAddr string `name:"grpc_addr"`
}

// NewGRPCServer 构造函数：创建并启动 gRPC HelloService
func NewGRPCServer(lifecycle fx.Lifecycle, server *Server) ServerOut {
	lis, err := net.Listen("tcp", GrpcPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	RegisterServer(s, server) // 注册服务实现

	lifecycle.Append(
		fx.Hook{
			OnStart: func(ctx context.Context) error {
				log.Println("gRPC server starting at", lis.Addr())
				// 在 goroutine 中启动 gRPC HelloService
				go func() {
					if err := s.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
						log.Fatalf("failed to serve gRPC: %v", err)
					}
				}()
				return nil
			},
			OnStop: func(ctx context.Context) error {
				log.Println("gRPC server gracefully shutting down.")
				s.GracefulStop()
				return nil
			},
		},
	)

	return ServerOut{
		GRPCServer: s,
		GRPCAddr:   "localhost" + GrpcPort, // 暴露地址
	}
}
