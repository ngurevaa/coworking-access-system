package auth

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgtype"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s PostgresStore) enterRoom(
	ctx context.Context,
	userID int64,
	roomID int64,
	passID [16]byte,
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
	`, userID).Scan(&role, &active)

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
		`, userID).Scan(&activeVisitID)

		if err == nil {
			operationErr = errAlreadyInside
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return RoomVisit{}, err
		}
	}

	now := time.Now()
	if operationErr == nil {
		var expiresAt time.Time
		err = tx.QueryRow(ctx, `
            SELECT expires_at FROM qr_passes
            WHERE id = $1 AND user_id = $2 AND room_id = $3
              AND issued_at <= $4 AND used_at IS NULL AND revoked_at IS NULL
            FOR UPDATE
        `, pgtype.UUID{Bytes: passID, Valid: true}, userID, roomID, now).Scan(&expiresAt)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			operationErr = errQRPassUnavailable
		case err != nil:
			return RoomVisit{}, err
		case !now.Before(expiresAt):
			operationErr = errQRPassExpired
		}
	}

	if operationErr == nil && role != "admin" {
		allowed, err := hasEntryWindow(ctx, tx, userID, roomID, now)
		if err != nil {
			return RoomVisit{}, err
		}
		if !allowed {
			operationErr = errEntryWindowRequired
		}
	}

	if operationErr == nil {
		rows, err := tx.Query(ctx, roomOccupancyQuery, role, userID, roomID, now)
		if err != nil {
			return RoomVisit{}, err
		}
		occupancy, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[roomOccupancy])
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			operationErr = errAccessDenied
		case err != nil:
			return RoomVisit{}, err
		case occupancy.Occupied+occupancy.Held-occupancy.OwnHeld >= capacity:
			operationErr = errRoomFull
		case role == "guest" &&
			occupancy.GuestOccupied+occupancy.GuestHeld-occupancy.OwnHeld >= capacity-reservedSeats:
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
			ctx, tx, userID, eventRoomID,
			EventEntry, false, &reason,
		); err != nil {
			return RoomVisit{}, err
		}

		if err := tx.Commit(ctx); err != nil {
			return RoomVisit{}, err
		}

		return RoomVisit{}, operationErr
	}

	if err := markQRPassUsed(ctx, tx, passID, now); err != nil {
		return RoomVisit{}, err
	}

	// создание активного посещения
	err = tx.QueryRow(ctx, `
		INSERT INTO room_visits (
			user_id, room_id, role_at_entry
		)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, room_id, role_at_entry,
		          entered_at, exited_at
	`, userID, roomID, role).Scan(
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
		ctx, tx, userID, &roomID,
		EventEntry, true, nil,
	); err != nil {
		return RoomVisit{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return RoomVisit{}, err
	}

	return visit, nil
}

func (s PostgresStore) activeVisit(ctx context.Context, userID int64) (*RoomVisit, error) {
	var visit RoomVisit
	err := s.db.QueryRow(ctx, `
        SELECT id, user_id, room_id, role_at_entry, entered_at
        FROM room_visits WHERE user_id = $1 AND exited_at IS NULL
    `, userID).Scan(&visit.ID, &visit.UserID, &visit.RoomID, &visit.RoleAtEntry, &visit.EnteredAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &visit, err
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
	case errors.Is(err, errQRPassUnavailable):
		return ReasonInvalidPass
	case errors.Is(err, errQRPassExpired):
		return ReasonPassExpired
	case errors.Is(err, errAccessDenied), errors.Is(err, errEntryWindowRequired):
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
