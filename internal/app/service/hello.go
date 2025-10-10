package service

import (
	"context"
	gw "learn_grpc/proto/gen/proto"
	"log"
	"time"

	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type HelloService struct {
	gw.UnimplementedGreeterServer
}

func (s *HelloService) SayHello(ctx context.Context, in *gw.HelloRequest) (*gw.HelloReply, error) {
	log.Printf("Received name: %v", in.GetName())

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		log.Println("metadata not found in context")
	}

	authHeader := ""
	authHeaders := md.Get("authorization")
	if len(authHeaders) > 0 {
		authHeader = authHeaders[0]
		log.Printf("Authorization Header Found: %s", authHeader)
	}

	message := "Hello " + in.GetName()
	if authHeader != "" {
		message += " (Auth Token received)"
	}

	return &gw.HelloReply{
		Message: message,
		SendAt:  timestamppb.New(time.Now()),
	}, nil
}
