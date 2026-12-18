package auth

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func insertAccessEvent(
	ctx context.Context,
	tx pgx.Tx,
	userID int64,
	roomID *int64,
	eventType string,
	success bool,
	reason *string,
) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO access_events (
			user_id, room_id, event_type, success, reason
		)
		VALUES ($1, $2, $3, $4, $5)
	`, userID, roomID, eventType, success, reason)

	return err
}
