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
	ctx, cancel := context.WithTimeout(context.Background(), time.Second) // this should fail
	// ctx, cancel := context.WithTimeout(context.Background(), time.Second*10) // this should succeed
	defer cancel()

	conn, err := grpc.Dial("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		log.Fatal(err)
	}

	client := proto.NewInterceptorServiceClient(conn)

	_, err = client.LongRunning(ctx, &proto.LongRunningRequest{})
	if err != nil {
		log.Fatal(err)
	}

	log.Println("rpc call successful")
}
