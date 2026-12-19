package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/ngurevaa/coworking-access-system/backend/internal/qrpass"
)

func createQRPass(ctx context.Context, tx pgx.Tx, userID int64, claims qrpass.Claims) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO qr_passes (id, user_id, room_id, issued_at, expires_at)
		VALUES ($1, $2, $3, $4, $5)
	`, pgtype.UUID{Bytes: claims.ID, Valid: true}, userID, claims.RoomID, claims.IssuedAt, claims.ExpiresAt())
	return err
}

func (s PostgresStore) issueQRPass(ctx context.Context, userID, roomID int64, signer *qrpass.Signer) (issuedQRPass, error) {
	var pass issuedQRPass
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		// Serialize pass issuance for a user and read their current role.
		var role string
		err := tx.QueryRow(ctx, "SELECT role FROM users WHERE id = $1 AND active FOR UPDATE", userID).Scan(&role)
		if errors.Is(err, pgx.ErrNoRows) {
			return errUnauthenticated
		}
		if err != nil {
			return err
		}

		var lockedRoomID int64
		err = tx.QueryRow(ctx, "SELECT id FROM rooms WHERE id = $1 AND active FOR UPDATE", roomID).Scan(&lockedRoomID)
		if errors.Is(err, pgx.ErrNoRows) {
			return errRoomNotFound
		}
		if err != nil {
			return err
		}

		rows, err := tx.Query(ctx, roomOccupancyQuery, role, userID, roomID)
		if err != nil {
			return err
		}
		occupancy, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[roomOccupancy])
		if errors.Is(err, pgx.ErrNoRows) {
			return errRoomAccessDenied
		}
		if err != nil {
			return err
		}
		room := occupancy.room()

		var inside bool
		err = tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM room_visits WHERE user_id = $1 AND exited_at IS NULL)
		`, userID).Scan(&inside)
		if err != nil {
			return err
		}
		switch {
		case inside:
			return errAlreadyInside
		case room.Available == 0:
			return errRoomFull
		case role == "guest" && room.GuestAvailable == 0:
			return errGuestSeatsFull
		}

		token, claims, err := signer.Sign(roomID, time.Now())
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			UPDATE qr_passes SET revoked_at = $2
			WHERE user_id = $1 AND used_at IS NULL AND revoked_at IS NULL
				AND issued_at <= $2 AND expires_at > $2
		`, userID, claims.IssuedAt)
		if err != nil {
			return err
		}
		if err := createQRPass(ctx, tx, userID, claims); err != nil {
			return err
		}
		pass = issuedQRPass{RoomID: roomID, Token: token, ExpiresAt: claims.ExpiresAt()}
		return nil
	})
	return pass, err
}

func (s PostgresStore) getQRPass(ctx context.Context, id [16]byte) (QRPass, error) {
	var pass QRPass
	var passID pgtype.UUID
	err := s.db.QueryRow(ctx, `
		SELECT id, user_id, room_id, issued_at, expires_at, used_at, revoked_at
		FROM qr_passes WHERE id = $1
	`, pgtype.UUID{Bytes: id, Valid: true}).Scan(
		&passID, &pass.UserID, &pass.RoomID, &pass.IssuedAt, &pass.ExpiresAt, &pass.UsedAt, &pass.RevokedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return QRPass{}, errQRPassNotFound
	}
	if err != nil {
		return QRPass{}, err
	}
	pass.ID = passID.Bytes
	return pass, nil
}

func (s PostgresStore) revokeQRPass(ctx context.Context, id [16]byte, now time.Time) error {
	result, err := s.db.Exec(ctx, `
		UPDATE qr_passes SET revoked_at = $2
		WHERE id = $1 AND used_at IS NULL AND revoked_at IS NULL
			AND issued_at <= $2 AND expires_at > $2
	`, pgtype.UUID{Bytes: id, Valid: true}, now)
	if err == nil && result.RowsAffected() == 0 {
		return errQRPassUnavailable
	}
	return err
}

// Keep consumption in the same transaction as the successful entry.
func markQRPassUsed(ctx context.Context, tx pgx.Tx, id [16]byte, now time.Time) error {
	result, err := tx.Exec(ctx, `
		UPDATE qr_passes SET used_at = $2
		WHERE id = $1 AND used_at IS NULL AND revoked_at IS NULL
			AND issued_at <= $2 AND expires_at > $2
	`, pgtype.UUID{Bytes: id, Valid: true}, now)
	if err == nil && result.RowsAffected() == 0 {
		return errQRPassUnavailable
	}
	return err
}
