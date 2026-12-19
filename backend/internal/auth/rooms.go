package auth

type Room struct {
	ID                    int64  `json:"id"`
	Name                  string `json:"name"`
	Capacity              int    `json:"capacity"`
	EmployeeReservedSeats int    `json:"employeeReservedSeats"`
	Occupied              int    `json:"occupied"`
	Held                  int    `json:"held"`
	OwnReservation        bool   `json:"ownReservation"`
	Available             int    `json:"available"`
	GuestLimit            int    `json:"guestLimit"`
	GuestOccupied         int    `json:"guestOccupied"`
	GuestAvailable        int    `json:"guestAvailable"`
}
