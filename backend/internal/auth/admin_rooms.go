package auth

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	errInvalidRoomSettings = errors.New("invalid room settings")
	errRoomNameTaken       = errors.New("room name already exists")
	errRoomCapacityInUse   = errors.New("room capacity in use")
)

type roomSettings struct {
	Name                  string `json:"name"`
	Capacity              int32  `json:"capacity"`
	EmployeeReservedSeats int32  `json:"employeeReservedSeats"`
}

func (settings *roomSettings) validate() error {
	settings.Name = strings.TrimSpace(settings.Name)
	if settings.Name == "" || strings.ContainsRune(settings.Name, 0) || utf8.RuneCountInString(settings.Name) > 100 ||
		settings.Capacity <= 0 || settings.EmployeeReservedSeats < 0 || settings.EmployeeReservedSeats > settings.Capacity {
		return errInvalidRoomSettings
	}
	return nil
}

func (h handler) createRoom(w http.ResponseWriter, r *http.Request, _ User) {
	var settings roomSettings
	if !readJSON(w, r, &settings) {
		return
	}
	if err := settings.validate(); err != nil {
		roomSettingsError(w, err)
		return
	}
	id, err := h.service.store.createRoom(r.Context(), settings)
	if err != nil {
		roomSettingsError(w, err)
		return
	}
	respond(w, http.StatusCreated, map[string]int64{"id": id})
}

func (h handler) updateRoom(w http.ResponseWriter, r *http.Request, _ User) {
	id, err := strconv.ParseInt(r.PathValue("roomId"), 10, 64)
	if err != nil || id <= 0 {
		fail(w, http.StatusBadRequest, "Некорректный идентификатор помещения")
		return
	}
	var settings roomSettings
	if !readJSON(w, r, &settings) {
		return
	}
	if err := settings.validate(); err != nil {
		roomSettingsError(w, err)
		return
	}
	if err := h.service.store.updateRoom(r.Context(), id, settings); err != nil {
		roomSettingsError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func roomSettingsError(w http.ResponseWriter, err error) {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, errInvalidRoomSettings):
		fail(w, http.StatusBadRequest, "Укажите название, положительную вместимость и корректный резерв для сотрудников")
	case errors.Is(err, errRoomNameTaken), errors.As(err, &pgErr) && pgErr.Code == "23505":
		fail(w, http.StatusConflict, "Помещение с таким названием уже существует")
	case errors.Is(err, errRoomCapacityInUse):
		fail(w, http.StatusConflict, "Новые лимиты меньше количества занятых и зарезервированных мест")
	case errors.Is(err, errRoomNotFound):
		fail(w, http.StatusNotFound, "Помещение не найдено")
	default:
		serverError(w, err)
	}
}

func (s PostgresStore) createRoom(ctx context.Context, settings roomSettings) (int64, error) {
	var id int64
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO rooms (name, capacity, employee_reserved_seats)
			VALUES ($1, $2, $3) ON CONFLICT (name) DO NOTHING RETURNING id
		`, settings.Name, settings.Capacity, settings.EmployeeReservedSeats).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return errRoomNameTaken
		}
		if err != nil {
			return err
		}
		// New shared rooms are open to guests and employees.
		_, err = tx.Exec(ctx, "INSERT INTO room_access_rules (room_id, role) VALUES ($1, 'guest'), ($1, 'employee')", id)
		return err
	})
	return id, err
}

func (s PostgresStore) updateRoom(ctx context.Context, id int64, settings roomSettings) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var lockedID int64
		err := tx.QueryRow(ctx, "SELECT id FROM rooms WHERE id = $1 AND active FOR UPDATE", id).Scan(&lockedID)
		if errors.Is(err, pgx.ErrNoRows) {
			return errRoomNotFound
		}
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, roomOccupancyQuery, "admin", int64(0), id, time.Now())
		if err != nil {
			return err
		}
		occupancy, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[roomOccupancy])
		if err != nil {
			return err
		}
		if occupancy.Occupied+occupancy.Held > int(settings.Capacity) ||
			occupancy.GuestOccupied+occupancy.GuestHeld > int(settings.Capacity-settings.EmployeeReservedSeats) {
			return errRoomCapacityInUse
		}
		_, err = tx.Exec(ctx, "UPDATE rooms SET name = $2, capacity = $3, employee_reserved_seats = $4 WHERE id = $1",
			id, settings.Name, settings.Capacity, settings.EmployeeReservedSeats)
		return err
	})
}
