package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/ngurevaa/coworking-access-system/backend/internal/qrpass"
)

func (s PostgresStore) createQRPass(ctx context.Context, userID int64, claims qrpass.Claims) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO qr_passes (id, user_id, room_id, issued_at, expires_at)
		VALUES ($1, $2, $3, $4, $5)
	`, pgtype.UUID{Bytes: claims.ID, Valid: true}, userID, claims.RoomID, claims.IssuedAt, claims.ExpiresAt())
	return err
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
