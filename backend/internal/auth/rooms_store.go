package auth

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type roomOccupancy struct {
	ID                    int64
	Name                  string
	Capacity              int
	EmployeeReservedSeats int
	Occupied              int
	GuestOccupied         int
	Held                  int
	GuestHeld             int
	OwnHeld               int
	OwnIssuedAt           *time.Time
}

const roomOccupancyQuery = `
		SELECT r.id, r.name, r.capacity, r.employee_reserved_seats,
			visits.occupied, visits.guest_occupied,
			passes.held, passes.guest_held, passes.own_held, passes.own_issued_at
		FROM rooms r
		CROSS JOIN LATERAL (
			SELECT count(*)::integer AS occupied,
				(count(*) FILTER (WHERE v.role_at_entry = 'guest'))::integer AS guest_occupied
			FROM room_visits v
			WHERE v.room_id = r.id AND v.exited_at IS NULL
		) visits
		CROSS JOIN LATERAL (
			SELECT count(*)::integer AS held,
				(count(*) FILTER (WHERE u.role = 'guest'))::integer AS guest_held,
				(count(*) FILTER (WHERE p.user_id = $2))::integer AS own_held,
				min(p.issued_at) FILTER (WHERE p.user_id = $2) AS own_issued_at
			FROM qr_passes p
			JOIN users u ON u.id = p.user_id AND u.active
			WHERE p.room_id = r.id AND p.used_at IS NULL AND p.revoked_at IS NULL
				AND p.issued_at <= $4::timestamptz AND p.expires_at > $4
		) passes
		WHERE r.active AND ($3::bigint IS NULL OR r.id = $3) AND (
			$1 = 'admin' OR EXISTS (
				SELECT 1
				FROM room_access_rules rule
				WHERE rule.room_id = r.id AND rule.role = $1
			) OR EXISTS (
				SELECT 1
				FROM user_room_access ura
				WHERE ura.room_id = r.id AND ura.user_id = $2
            ) OR EXISTS (
                SELECT 1 FROM room_entry_windows ew WHERE ew.room_id = r.id AND ew.user_id = $2
                AND ew.starts_at <= $4 AND ew.ends_at > $4
            )
		)
		ORDER BY r.id
	`

func (s PostgresStore) listRooms(ctx context.Context, user User) ([]Room, error) {
	rows, err := s.db.Query(ctx, roomOccupancyQuery, user.Role, user.ID, nil, time.Now())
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
		Held:                  occupancy.Held,
		OwnReservation:        occupancy.OwnHeld > 0,
		Available:             max(0, occupancy.Capacity-occupancy.Occupied-occupancy.Held),
		GuestLimit:            max(0, occupancy.Capacity-occupancy.EmployeeReservedSeats),
		GuestOccupied:         occupancy.GuestOccupied,
	}
	room.GuestAvailable = min(room.Available, max(0, room.GuestLimit-room.GuestOccupied-occupancy.GuestHeld))
	return room
}
