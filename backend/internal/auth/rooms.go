package auth

import "context"

type Room struct {
	ID                    int64  `json:"id"`
	Name                  string `json:"name"`
	Capacity              int    `json:"capacity"`
	EmployeeReservedSeats int    `json:"employeeReservedSeats"`
	Occupied              int    `json:"occupied"`
	Available             int    `json:"available"`
	GuestLimit            int    `json:"guestLimit"`
	GuestOccupied         int    `json:"guestOccupied"`
	GuestAvailable        int    `json:"guestAvailable"`
}

func (s *Service) listRooms(ctx context.Context, token string) ([]Room, error) {
	user, err := s.currentUser(ctx, token)
	if err != nil {
		return nil, err
	}
	return s.store.listRooms(ctx, user)
}
