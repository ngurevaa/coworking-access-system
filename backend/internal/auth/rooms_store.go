package auth

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type roomOccupancy struct {
	ID                    int64
	Name                  string
	Capacity              int
	EmployeeReservedSeats int
	Occupied              int
	GuestOccupied         int
}

const roomOccupancyQuery = `
		SELECT r.id, r.name, r.capacity, r.employee_reserved_seats,
			count(v.id)::integer AS occupied,
			(count(v.id) FILTER (WHERE v.role_at_entry = 'guest'))::integer AS guest_occupied
		FROM rooms r
		LEFT JOIN room_visits v ON v.room_id = r.id AND v.exited_at IS NULL
		WHERE r.active AND ($3::bigint IS NULL OR r.id = $3) AND (
			$1 = 'admin' OR EXISTS (
				SELECT 1
				FROM room_access_rules rule
				WHERE rule.room_id = r.id AND rule.role = $1
			) OR EXISTS (
				SELECT 1
				FROM user_room_access ura
				WHERE ura.room_id = r.id AND ura.user_id = $2
			)
		)
		GROUP BY r.id
		ORDER BY r.id
	`

func (s PostgresStore) listRooms(ctx context.Context, user User) ([]Room, error) {
	rows, err := s.db.Query(ctx, roomOccupancyQuery, user.Role, user.ID, nil)
	if err != nil {
		return nil, err
	}
	occupancies, err := pgx.CollectRows(rows, pgx.RowToStructByPos[roomOccupancy])
	if err != nil {
		return nil, err
	}
	rooms := make([]Room, len(occupancies))
	for i, occupancy := range occupancies {
		rooms[i] = occupancy.room()
	}
	return rooms, nil
}

func (occupancy roomOccupancy) room() Room {
	room := Room{
		ID:                    occupancy.ID,
		Name:                  occupancy.Name,
		Capacity:              occupancy.Capacity,
		EmployeeReservedSeats: occupancy.EmployeeReservedSeats,
		Occupied:              occupancy.Occupied,
		Available:             max(0, occupancy.Capacity-occupancy.Occupied),
		GuestLimit:            max(0, occupancy.Capacity-occupancy.EmployeeReservedSeats),
		GuestOccupied:         occupancy.GuestOccupied,
	}
	room.GuestAvailable = min(room.Available, max(0, room.GuestLimit-room.GuestOccupied))
	return room
}
