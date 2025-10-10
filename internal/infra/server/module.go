package server

import (
	"learn_grpc/internal/handler"

	"go.uber.org/fx"
)

var GRPCGatewayModule = fx.Module(
	"gateway",
	fx.Provide(handler.NewHTTPMux),
	fx.Provide(handler.NewGatewayMux),
	fx.Invoke(NewHTTPGateway),
)

var GRPCServiceModule = fx.Module(
	"grpcservice",
	fx.Provide(NewServer),
	fx.Provide(NewGRPCServer),
)
