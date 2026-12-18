package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (s PostgresStore) enterRoom(
	ctx context.Context,
	user User,
	roomID int64,
) (RoomVisit, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return RoomVisit{}, err
	}
	defer tx.Rollback(ctx)

	var visit RoomVisit
	var operationErr error

	// актуальная роль и стату пользователя.
	var role string
	var active bool

	err = tx.QueryRow(ctx, `
		SELECT role, active
		FROM users
		WHERE id = $1
		FOR UPDATE
	`, user.ID).Scan(&role, &active)

	if errors.Is(err, pgx.ErrNoRows) {
		operationErr = errUserInactive
	} else if err != nil {
		return RoomVisit{}, err
	} else if !active {
		operationErr = errUserInactive
	}

	// проверка помещения при активном пользователе
	var roomExists bool
	var roomActive bool
	var capacity int
	var reservedSeats int

	if operationErr == nil {
		err = tx.QueryRow(ctx, `
			SELECT active, capacity, employee_reserved_seats
			FROM rooms
			WHERE id = $1
			FOR UPDATE
		`, roomID).Scan(&roomActive, &capacity, &reservedSeats)

		if errors.Is(err, pgx.ErrNoRows) {
			operationErr = errRoomNotFound
		} else if err != nil {
			return RoomVisit{}, err
		} else {
			roomExists = true
			if !roomActive {
				operationErr = errRoomInactive
			}
		}
	}

	// проверка только одного активного посещения
	if operationErr == nil {
		var activeVisitID int64
		err = tx.QueryRow(ctx, `
			SELECT id
			FROM room_visits
			WHERE user_id = $1 AND exited_at IS NULL
			LIMIT 1
		`, user.ID).Scan(&activeVisitID)

		if err == nil {
			operationErr = errAlreadyInside
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return RoomVisit{}, err
		}
	}

	// проверка права доступа
	if operationErr == nil {
		var allowed bool

		err = tx.QueryRow(ctx, `
			SELECT
				$1 = 'admin'
				OR EXISTS (
					SELECT 1
					FROM room_access_rules
					WHERE room_id = $2 AND role = $1
				)
				OR EXISTS (
					SELECT 1
					FROM user_room_access
					WHERE room_id = $2 AND user_id = $3
				)
		`, role, roomID, user.ID).Scan(&allowed)

		if err != nil {
			return RoomVisit{}, err
		}
		if !allowed {
			operationErr = errAccessDenied
		}
	}

	// проврека общей вместимости и лимита для гостей.
	if operationErr == nil {
		var occupied int
		var guestOccupied int

		err = tx.QueryRow(ctx, `
			SELECT
				count(*)::integer,
				count(*) FILTER (
					WHERE role_at_entry = 'guest'
				)::integer
			FROM room_visits
			WHERE room_id = $1 AND exited_at IS NULL
		`, roomID).Scan(&occupied, &guestOccupied)

		if err != nil {
			return RoomVisit{}, err
		}

		if occupied >= capacity {
			operationErr = errRoomFull
		} else if role == "guest" &&
			guestOccupied >= capacity-reservedSeats {
			operationErr = errGuestSeatsFull
		}
	}

	// фиксация события при отказе, без создания посещения
	if operationErr != nil {
		reason := accessReason(operationErr)

		var eventRoomID *int64
		if roomExists {
			eventRoomID = &roomID
		}

		if err := insertAccessEvent(
			ctx, tx, user.ID, eventRoomID,
			EventEntry, false, &reason,
		); err != nil {
			return RoomVisit{}, err
		}

		if err := tx.Commit(ctx); err != nil {
			return RoomVisit{}, err
		}

		return RoomVisit{}, operationErr
	}

	// создание активного посещения
	err = tx.QueryRow(ctx, `
		INSERT INTO room_visits (
			user_id, room_id, role_at_entry
		)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, room_id, role_at_entry,
		          entered_at, exited_at
	`, user.ID, roomID, role).Scan(
		&visit.ID,
		&visit.UserID,
		&visit.RoomID,
		&visit.RoleAtEntry,
		&visit.EnteredAt,
		&visit.ExitedAt,
	)
	if err != nil {
		return RoomVisit{}, err
	}

	// успешное событие входа
	if err := insertAccessEvent(
		ctx, tx, user.ID, &roomID,
		EventEntry, true, nil,
	); err != nil {
		return RoomVisit{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return RoomVisit{}, err
	}

	return visit, nil
}

func (s PostgresStore) exitRoom(
	ctx context.Context,
	user User,
) (RoomVisit, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return RoomVisit{}, err
	}
	defer tx.Rollback(ctx)

	var userID int64
	err = tx.QueryRow(ctx, `
		SELECT id
		FROM users
		WHERE id = $1
		FOR UPDATE
	`, user.ID).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		return RoomVisit{}, errNoActiveVisit
	}
	if err != nil {
		return RoomVisit{}, err
	}

	var visit RoomVisit

	err = tx.QueryRow(ctx, `
		UPDATE room_visits
		SET exited_at = now()
		WHERE user_id = $1 AND exited_at IS NULL
		RETURNING id, user_id, room_id, role_at_entry,
		          entered_at, exited_at
	`, user.ID).Scan(
		&visit.ID,
		&visit.UserID,
		&visit.RoomID,
		&visit.RoleAtEntry,
		&visit.EnteredAt,
		&visit.ExitedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return RoomVisit{}, errNoActiveVisit
	}
	if err != nil {
		return RoomVisit{}, err
	}

	if err := insertAccessEvent(
		ctx, tx, user.ID, &visit.RoomID,
		EventExit, true, nil,
	); err != nil {
		return RoomVisit{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return RoomVisit{}, err
	}

	return visit, nil
}

func accessReason(err error) string {
	switch {
	case errors.Is(err, errRoomNotFound):
		return "room_not_found"
	case errors.Is(err, errRoomInactive):
		return "room_inactive"
	case errors.Is(err, errUserInactive):
		return ReasonUserInactive
	case errors.Is(err, errAccessDenied):
		return ReasonAccessDenied
	case errors.Is(err, errRoomFull):
		return ReasonRoomFull
	case errors.Is(err, errGuestSeatsFull):
		return ReasonGuestSeatsFull
	case errors.Is(err, errAlreadyInside):
		return ReasonAlreadyInside
	default:
		return "unknown"
	}
}
