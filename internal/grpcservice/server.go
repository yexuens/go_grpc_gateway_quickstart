package grpcservice

import (
	"learn_grpc/internal/grpcservice/service"
	gw "learn_grpc/proto" // 替换为您自己的模块路径

	"google.golang.org/grpc"
)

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
