package interceptor

import (
	"context"
	"fmt"
	"log"
	"time"

	"example.com/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Service struct {
	proto.UnimplementedInterceptorServiceServer
}

func (s Service) SayHello(ctx context.Context, request *proto.SayHelloRequest) (*proto.SayHelloResponse, error) {
	start := time.Now()

	md, ok := metadata.FromIncomingContext((ctx))
	if !ok || len(md["x-request-id"]) == 0 {
		return nil, status.Error(codes.InvalidArgument, "mising request-id")
	}

	requestID := md[`x-request-id`][0]

	log.Printf("request id: %s", requestID)

	header := metadata.New(map[string]string{"request-start-timestamp": start.String()})
	err := grpc.SendHeader(ctx, header)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to send header")
	}

	trailer := metadata.New(map[string]string{"request-end-timestamp": time.Now().String()})
	err = grpc.SetTrailer(ctx, trailer)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to send trailer")
	}

	return &proto.SayHelloResponse{
		Message: fmt.Sprintf("Hello: %s", request.GetName()),
	}, nil
}

func (s Service) LongRunning(ctx context.Context, req *proto.LongRunningRequest) (*proto.LongRunningResponse, error) {
	select {
	case <-time.Tick(time.Second * 5):
		log.Println("finshed waiting, not end request successfully")
	case <-ctx.Done():
		log.Println("context cancelled")
		return nil, ctx.Err()
	}

	return &proto.LongRunningResponse{}, nil
}

func (s Service) Protected(ctx context.Context, req *proto.ProtectedRequest) (*proto.ProtectedResponse, error) {
	userID, ok := ctx.Value(userIDCtxKey).(string)
	if !ok {
		return nil, status.Error(codes.FailedPrecondition, "user id missing")
	}

	return &proto.ProtectedResponse{
		UserId: userID,
	}, nil
}
