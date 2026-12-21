package auth

import (
	"context"
	"errors"

	"github.com/ngurevaa/coworking-access-system/backend/internal/qrpass"
)

var (
	errRoomInactive  = errors.New("room is inactive")
	errUserInactive  = errors.New("user is inactive")
	errAccessDenied  = errors.New("access denied")
	errQRPassExpired = errors.New("QR pass expired")
	errNoActiveVisit = errors.New("user has no active visit")
)

func (s *Service) enterWithPass(ctx context.Context, claims qrpass.Claims) error {
	pass, err := s.store.getQRPass(ctx, claims.ID)
	if errors.Is(err, errQRPassNotFound) {
		if err := s.store.recordRejectedScan(ctx, claims.ID, claims.RoomID, ReasonInvalidPass); err != nil {
			return err
		}
		return errQRPassUnavailable
	}
	if err != nil {
		return err
	}
	if pass.RoomID != claims.RoomID {
		if err := s.store.recordRejectedScan(ctx, claims.ID, claims.RoomID, ReasonInvalidPass); err != nil {
			return err
		}
		return errQRPassUnavailable
	}

	_, err = s.store.enterRoom(ctx, pass.UserID, pass.RoomID, claims.ID)
	return err
}

func (s *Service) exitRoom(
	ctx context.Context,
	user User,
) (RoomVisit, error) {
	return s.store.exitRoom(ctx, user)
}
