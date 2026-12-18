package auth

import (
	"context"
	"errors"
)

var (
	errRoomNotFound   = errors.New("room not found")
	errRoomInactive   = errors.New("room is inactive")
	errUserInactive   = errors.New("user is inactive")
	errAccessDenied   = errors.New("access denied")
	errRoomFull       = errors.New("room is full")
	errGuestSeatsFull = errors.New("guest seats are full")
	errAlreadyInside  = errors.New("user is already inside a room")
	errNoActiveVisit  = errors.New("user has no active visit")
)

func (s *Service) enterRoom(
	ctx context.Context,
	user User,
	roomID int64,
) (RoomVisit, error) {
	return s.store.enterRoom(ctx, user, roomID)
}

func (s *Service) exitRoom(
	ctx context.Context,
	user User,
) (RoomVisit, error) {
	return s.store.exitRoom(ctx, user)
}
