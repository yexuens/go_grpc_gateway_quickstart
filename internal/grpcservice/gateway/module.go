package gateway

import (
	"context"
	"errors"
	"log"
	"net/http"

	"learn_grpc/internal/handler"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"go.uber.org/fx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const HttpPort = ":8080"

type GatewayIn struct {
	fx.In

	// 从 grpcservice 模块获取的地址
	GRPCAddr string `name:"grpc_addr"`
	// 自动生成的 http.ServeMux
	HTTPMux *http.ServeMux
	// 自动生成的 gRPC-Gateway Mux
	GatewayMux *runtime.ServeMux
}

// NewHTTPGateway 创建 gRPC 连接并注册 Gateway
func NewHTTPGateway(lc fx.Lifecycle, in GatewayIn) error {
	ctx := context.Background()

	// 1. 创建 gRPC 客户端连接 (预热连接)
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	log.Println("Establishing gRPC client connection to:", in.GRPCAddr)
	conn, err := grpc.DialContext(ctx, in.GRPCAddr, opts...)
	if err != nil {
		return err
	}

	// 2. 注册 gRPC-Gateway Handler
	if err := handler.RegisterGateway(ctx, in.GatewayMux, conn); err != nil {
		conn.Close()
		return err
	}

	// 3. 将 Gateway Mux 注册到 HTTP Mux
	handler.RegisterGatewayHandler(in.HTTPMux, in.GatewayMux)

	// 4. 启动 HTTP Server (通过 Fx Lifecycle)
	server := &http.Server{
		Addr:    HttpPort,
		Handler: in.HTTPMux,
	}

	lc.Append(
		fx.Hook{
			OnStart: func(ctx context.Context) error {
				log.Println("HTTP server starting at", server.Addr)
				log.Println("OpenAPI Docs available at http://localhost:8080/docs")

				go func() {
					if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
						log.Fatalf("failed to serve HTTP: %v", err)
					}
				}()

				return nil
			},
			OnStop: func(ctx context.Context) error {
				log.Println("Closing gRPC client connection.")
				_ = conn.Close()
				log.Println("HTTP server shutting down.")
				return server.Shutdown(ctx)
			},
		},
	)

	return nil
}

var Module = fx.Module(
	"gateway",
	fx.Provide(handler.NewHTTPMux),
	fx.Provide(handler.NewGatewayMux),
	fx.Invoke(NewHTTPGateway),
)
