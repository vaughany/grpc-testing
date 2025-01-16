package main

import (
	"context"
	"log"
	"time"

	"example.com/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx := context.Background()

	conn, err := grpc.Dial("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
		grpc.WithChainUnaryInterceptor(
			func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
				start := time.Now()

				err := invoker(ctx, method, req, reply, cc, opts...)

				log.Printf("request %s took %s", method, time.Since(start))

				return err
			},
			func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
				log.Printf("sending request: %s", method)

				err := invoker(ctx, method, req, reply, cc, opts...)

				log.Printf("response received from server: %s", method)

				return err
			},
		),
	)

	client := proto.NewInterceptorServiceClient(conn)

	res, err := client.SayHello(ctx, &proto.SayHelloRequest{
		Name: "Paul",
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("response received on client: %s", res.GetMessage())
}
