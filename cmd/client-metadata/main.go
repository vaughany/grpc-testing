package main

import (
	"context"
	"log"

	"example.com/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

func main() {
	ctx := context.Background()

	conn, err := grpc.Dial("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		log.Fatal(err)
	}

	client := proto.NewInterceptorServiceClient(conn)

	md := metadata.Pairs("x-request-id", "12345")
	ctx = metadata.NewOutgoingContext(ctx, md)

	var (
		headers  = metadata.New(map[string]string{})
		trailers = metadata.New(map[string]string{})
	)

	res, err := client.SayHello(ctx, &proto.SayHelloRequest{
		Name: "Paul",
	},
		grpc.Header(&headers),
		grpc.Trailer(&trailers),
		// grpc.MaxCallRecvMsgSize(10),
		// grpc.MaxCallSendMsgSize(5),
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("response received on client: %s", res.GetMessage())
	log.Printf("headers: %s", headers)
	log.Printf("trailers: %s", trailers)
}
