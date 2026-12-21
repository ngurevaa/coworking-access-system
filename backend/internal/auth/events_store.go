package auth

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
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
			user_id, room_id, event_type, success, reason, role_at_event
		)
		VALUES ($1, $2, $3, $4, $5, (SELECT role FROM users WHERE id = $1))
	`, userID, roomID, eventType, success, reason)

	return err
}

// Keep unknown users and rooms nullable when a QR cannot be identified.
func (s PostgresStore) recordRejectedScan(ctx context.Context, passID [16]byte, roomID int64, reason string) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO access_events (user_id, room_id, event_type, success, reason, role_at_event)
		SELECT p.user_id, p.room_id, 'entry', false, $3, u.role
		FROM (SELECT 1) AS attempt
		LEFT JOIN qr_passes p ON p.id = $1 AND p.room_id = $2
		LEFT JOIN users u ON u.id = p.user_id
	`, pgtype.UUID{Bytes: passID, Valid: roomID > 0}, roomID, reason)
	return err
}

type adminAccessEvent struct {
	AccessEvent
	UserName  *string `json:"userName,omitempty"`
	UserEmail *string `json:"userEmail,omitempty"`
	RoomName  *string `json:"roomName,omitempty"`
	Role      *string `json:"role,omitempty"`
}

func (s PostgresStore) listAccessEvents(ctx context.Context, before int64) ([]adminAccessEvent, error) {
	rows, err := s.db.Query(ctx, `
		SELECT e.id, e.user_id, e.room_id, e.event_type, e.success, e.reason, e.created_at,
		       u.name, u.email, r.name, COALESCE(e.role_at_event, u.role)
		FROM access_events e
		LEFT JOIN users u ON u.id = e.user_id
		LEFT JOIN rooms r ON r.id = e.room_id
		WHERE ($1::bigint = 0 OR e.id < $1)
		  AND (e.event_type = 'entry' OR e.success)
		ORDER BY e.id DESC LIMIT 100
	`, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := make([]adminAccessEvent, 0)
	for rows.Next() {
		var event adminAccessEvent
		if err := rows.Scan(&event.ID, &event.UserID, &event.RoomID, &event.EventType, &event.Success, &event.Reason, &event.CreatedAt, &event.UserName, &event.UserEmail, &event.RoomName, &event.Role); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}
