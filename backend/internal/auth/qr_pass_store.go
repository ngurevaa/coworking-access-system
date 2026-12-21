package auth

import (
	"context"
	"encoding/hex"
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

func (s PostgresStore) issueQRPass(ctx context.Context, userID, roomID int64, digest []byte, signer *qrpass.Signer) (issuedQRPass, error) {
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
		var sessionActive bool
		err = tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM sessions WHERE token_hash = $1 AND user_id = $2
				AND expires_at > clock_timestamp())
		`, digest, userID).Scan(&sessionActive)
		if err != nil {
			return err
		}
		if !sessionActive {
			return errUnauthenticated
		}

		var lockedRoomID int64
		err = tx.QueryRow(ctx, "SELECT id FROM rooms WHERE id = $1 AND active FOR UPDATE", roomID).Scan(&lockedRoomID)
		if errors.Is(err, pgx.ErrNoRows) {
			return errRoomNotFound
		}
		if err != nil {
			return err
		}

		// Read occupancy after the room lock, including outstanding reservations.
		now := time.Now().UTC().Truncate(time.Millisecond)
		if role != "admin" {
			allowed, err := hasEntryWindow(ctx, tx, userID, roomID, now)
			if err != nil {
				return err
			}
			if !allowed {
				return errEntryWindowRequired
			}
		}
		rows, err := tx.Query(ctx, roomOccupancyQuery, role, userID, roomID, now)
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
		case room.Occupied+room.Held-occupancy.OwnHeld >= room.Capacity:
			return errRoomFull
		case role == "guest" && room.GuestOccupied+occupancy.GuestHeld-occupancy.OwnHeld >= room.GuestLimit:
			return errGuestSeatsFull
		}

		issuedAt := now
		if occupancy.OwnIssuedAt != nil {
			// Reloading the same pass can replace its token but cannot extend its reservation.
			issuedAt = *occupancy.OwnIssuedAt
		}
		token, claims, err := signer.Sign(roomID, issuedAt)
		if err != nil {
			return err
		}
		if err := revokeUserQRPasses(ctx, tx, userID, now); err != nil {
			return err
		}
		if err := createQRPass(ctx, tx, userID, claims); err != nil {
			return err
		}
		pass = issuedQRPass{
			PassID: hex.EncodeToString(claims.ID[:]), RoomID: roomID,
			Token: token, ExpiresAt: claims.ExpiresAt(),
		}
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

func revokeUserQRPasses(ctx context.Context, tx pgx.Tx, userID int64, now time.Time) error {
	_, err := tx.Exec(ctx, `
		UPDATE qr_passes SET revoked_at = $2
		WHERE user_id = $1 AND used_at IS NULL AND revoked_at IS NULL
			AND issued_at <= $2 AND expires_at > $2
	`, userID, now)
	return err
}

func (s PostgresStore) revokeQRPass(ctx context.Context, userID, roomID int64, id [16]byte, now time.Time) error {
	result, err := s.db.Exec(ctx, `
		UPDATE qr_passes SET revoked_at = $4
		WHERE id = $1 AND user_id = $2 AND room_id = $3
			AND used_at IS NULL AND revoked_at IS NULL
			AND issued_at <= $4 AND expires_at > $4
	`, pgtype.UUID{Bytes: id, Valid: true}, userID, roomID, now)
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
