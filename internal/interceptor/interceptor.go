package interceptor

import (
	"context"
	"errors"

	"example.com/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const userIDCtxKey = "user_id"

type Validator interface {
	ValidateToken(ctx context.Context, token string) (string, error)
}

type middleware struct {
	validator Validator
}

func NewMiddleware(validator Validator) (*middleware, error) {
	if validator == nil {
		return nil, errors.New("validator cannot be nil")
	}

	return &middleware{validator: validator}, nil
}

func (m *middleware) UnaryAuthMiddleware(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	if info.FullMethod != proto.InterceptorService_Protected_FullMethodName {
		return handler(ctx, req)
	}

	token, err := getTokenFromMetadata(ctx)
	if err != nil {
		return nil, status.Error(codes.PermissionDenied, "token must be provided")
	}

	userID, err := m.validator.ValidateToken(ctx, token)
	if err != nil {
		return nil, status.Error(codes.PermissionDenied, "invalid token")
	}

	ctx = context.WithValue(ctx, userIDCtxKey, userID)

	return handler(ctx, req)
}

func getTokenFromMetadata(ctx context.Context) (string, error) {
	meta, ok := metadata.FromIncomingContext(ctx)
	if !ok || len(meta["authorization"]) != 1 {
		return "", errors.New("token not found in metadata")
	}

	return meta["authorization"][0], nil
}
