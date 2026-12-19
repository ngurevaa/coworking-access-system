package auth

import (
	"context"
	"errors"
	"time"
)

var (
	errQRPassNotFound    = errors.New("QR pass not found")
	errQRPassUnavailable = errors.New("QR pass is not available")
)

type QRPass struct {
	ID        [16]byte
	UserID    int64
	RoomID    int64
	IssuedAt  time.Time
	ExpiresAt time.Time
	UsedAt    *time.Time
	RevokedAt *time.Time
}

type PassClaims struct {
	PassID    string
	UserID    int64
	RoomID    int64
	ExpiresAt time.Time
}

type PassVerifier interface {
	Verify(ctx context.Context, token string) (PassClaims, error)
}
