package main

import (
	"log"
	"net"
	"os"

	"example.com/internal/auth"
	"example.com/internal/interceptor"
	"example.com/proto"
	"google.golang.org/grpc"
)

func main() {
	jwtSecret, ok := os.LookupEnv("JWT_SECRET")
	if !ok {
		log.Fatal("JWT_SECRET env var missing")
	}

	authService, err := auth.NewService(jwtSecret)
	if err != nil {
		log.Fatal(err)
	}

	middleware, err := interceptor.NewMiddleware(authService)

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(middleware.UnaryAuthMiddleware))

	interceptorService := interceptor.Service{}

	proto.RegisterInterceptorServiceServer(grpcServer, interceptorService)

	listen, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("starting grpc server")
	if err := grpcServer.Serve(listen); err != nil {
		log.Fatal(err)
	}
}
