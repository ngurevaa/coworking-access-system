package auth

import "time"

type AccessEvent struct {
	ID        int64     `json:"id"`
	UserID    *int64    `json:"userId,omitempty"`
	RoomID    *int64    `json:"roomId,omitempty"`
	EventType string    `json:"eventType"`
	Success   bool      `json:"success"`
	Reason    *string   `json:"reason,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type RoomVisit struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"userId"`
	RoomID      int64      `json:"roomId"`
	RoleAtEntry string     `json:"roleAtEntry"`
	EnteredAt   time.Time  `json:"enteredAt"`
	ExitedAt    *time.Time `json:"exitedAt,omitempty"`
}

const (
	EventEntry = "entry"
	EventExit  = "exit"
)

const (
	ReasonInvalidPass    = "invalid_pass"
	ReasonPassExpired    = "pass_expired"
	ReasonPassUsed       = "pass_used"
	ReasonAccessDenied   = "access_denied"
	ReasonRoomFull       = "room_full"
	ReasonGuestSeatsFull = "guest_seats_full"
	ReasonUserInactive   = "user_inactive"
	ReasonAlreadyInside  = "already_inside"
	ReasonNoActiveVisit  = "no_active_visit"
)
