package main

import (
	"context"
	"learn_grpc/internal/app/user"
	"learn_grpc/internal/infra/db"
	"learn_grpc/internal/infra/redisclient"
	"learn_grpc/internal/infra/server"
	"log"

	"go.uber.org/fx"
)

func main() {
	fx.New(
		server.GRPCGatewayModule,
		server.GRPCServiceModule,
		db.GormModelModule,
		redisclient.RedisClientModule,
		user.UserModule,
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
