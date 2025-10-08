package main

import (
	"context"
	"learn_grpc/internal/grpcservice"
	"learn_grpc/internal/grpcservice/gateway"
	"log"

	"go.uber.org/fx"
)

func main() {
	fx.New(
		grpcservice.Module,
		gateway.Module,
		fx.Invoke(registerHooks),
	).Run()
}

func registerHooks(lifecycle fx.Lifecycle) {
	lifecycle.Append(
		fx.Hook{
			OnStart: func(ctx context.Context) error {
				log.Println("Application is starting up...")
				return nil
			},
			OnStop: func(ctx context.Context) error {
				log.Println("Application is gracefully shutting down.")
				return nil
			},
		},
	)
}
