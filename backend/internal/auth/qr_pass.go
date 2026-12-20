package auth

import (
	"context"
	"errors"
	"time"
)

var (
	errQRPassNotFound    = errors.New("QR pass not found")
	errQRPassUnavailable = errors.New("QR pass is not available")
	errRoomNotFound      = errors.New("room not found")
	errRoomAccessDenied  = errors.New(ReasonAccessDenied)
	errRoomFull          = errors.New(ReasonRoomFull)
	errGuestSeatsFull    = errors.New(ReasonGuestSeatsFull)
	errAlreadyInside     = errors.New(ReasonAlreadyInside)
)

type issuedQRPass struct {
	PassID    string    `json:"passId"`
	RoomID    int64     `json:"roomId"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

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
