package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

const claimID = "id"

type service struct {
	secret []byte
}

func NewService(secret string) (*service, error) {
	if len(secret) == 0 {
		return nil, errors.New("secret cannot be empty")
	}

	return &service{secret: []byte(secret)}, nil
}

func (s *service) IssueToken(ctx context.Context, userID string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		claimID: userID,
	})

	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("failed to sign the jwt: %w", err)
	}

	return signed, nil
}

func (s *service) ValidateToken(ctx context.Context, token string) (string, error) {
	decodedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return s.secret, nil
	})

	if err != nil {
		return "", fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := decodedToken.Claims.(jwt.MapClaims)
	if !decodedToken.Valid || !ok {
		return "", errors.New("failed to extract claims")
	}

	id, ok := claims[claimID].(string)
	if !ok {
		return "", errors.New("cannot extract user ID from claims")
	}

	return id, nil
}
