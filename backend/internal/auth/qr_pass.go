package auth

import (
	"context"
	"time"
)

type PassClaims struct {
	PassID    string
	UserID    int64
	RoomID    int64
	ExpiresAt time.Time
}

type PassVerifier interface {
	Verify(ctx context.Context, token string) (PassClaims, error)
}
