package handler

import (
	"context"
	gw "learn_grpc/proto"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

func HeaderMatcher(key string) (string, bool) {
	if key == "Authorization" {
		return "authorization", true
	}
	return runtime.DefaultHeaderMatcher(key)
}

func NewHTTPMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/swagger.json", ServeSwagger)
	mux.HandleFunc("/docs", ServeDocs)
	return mux
}

func NewGatewayMux() *runtime.ServeMux {
	return runtime.NewServeMux(
		runtime.WithIncomingHeaderMatcher(HeaderMatcher),
	)
}

func RegisterGatewayHandler(httpMux *http.ServeMux, gatewayMux *runtime.ServeMux) {
	httpMux.Handle("/", gatewayMux)
}

func RegisterGateway(ctx context.Context, gatewayMux *runtime.ServeMux, conn *grpc.ClientConn) error {
	return gw.RegisterGreeterHandler(ctx, gatewayMux, conn)
}
