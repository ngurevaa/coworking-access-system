package auth

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

var errEntryWindowRequired = errors.New("no active entry window")

func hasEntryWindow(ctx context.Context, tx pgx.Tx, userID, roomID int64, now time.Time) (bool, error) {
	var allowed bool
	err := tx.QueryRow(ctx, `
  SELECT EXISTS (SELECT 1 FROM room_entry_windows
   WHERE user_id = $1 AND room_id = $2 AND starts_at <= $3 AND ends_at > $3)
 `, userID, roomID, now).Scan(&allowed)
	return allowed, err
}

func (h handler) grantEntryWindow(w http.ResponseWriter, r *http.Request, _ User) {
	var input struct {
		UserID   int64     `json:"userId"`
		RoomID   int64     `json:"roomId"`
		StartsAt time.Time `json:"startsAt"`
		EndsAt   time.Time `json:"endsAt"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if input.UserID <= 0 || input.RoomID <= 0 || input.StartsAt.IsZero() ||
		!input.StartsAt.Before(input.EndsAt) || !input.EndsAt.After(time.Now()) {
		fail(w, http.StatusBadRequest, "Укажите пользователя, помещение и действительный интервал допуска")
		return
	}

	granted, err := h.service.store.grantEntryWindow(r.Context(), input.UserID, input.RoomID, input.StartsAt, input.EndsAt)
	switch {
	case err != nil:
		serverError(w, err)
	case !granted:
		fail(w, http.StatusNotFound, "Активный пользователь или помещение не найдены")
	default:
		respond(w, http.StatusCreated, input)
	}
}

func (s PostgresStore) grantEntryWindow(ctx context.Context, userID, roomID int64, startsAt, endsAt time.Time) (bool, error) {
	result, err := s.db.Exec(ctx, `
   INSERT INTO room_entry_windows (user_id, room_id, starts_at, ends_at)
   SELECT u.id, r.id, $3, $4 FROM users u CROSS JOIN rooms r
   WHERE u.id = $1 AND r.id = $2 AND u.active AND r.active
   ON CONFLICT (user_id, room_id, starts_at) DO UPDATE SET ends_at = EXCLUDED.ends_at
 `, userID, roomID, startsAt, endsAt)
	return err == nil && result.RowsAffected() > 0, err
}
