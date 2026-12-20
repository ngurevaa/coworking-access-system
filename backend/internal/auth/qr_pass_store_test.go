package auth

import (
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ngurevaa/coworking-access-system/backend/internal/qrpass"
)

func TestQRPassStorage(t *testing.T) {
	ctx := t.Context()
	db := testDatabase(t)
	store := NewPostgresStore(db)
	hash, err := hashPassword(rand.Text())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.createUser(ctx, "qr@example.test", "Guest", hash, "guest"); err != nil {
		t.Fatal(err)
	}
	var userID, roomID int64
	if err := db.QueryRow(ctx, "SELECT id FROM users WHERE email = 'qr@example.test'").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, "SELECT id FROM rooms ORDER BY id LIMIT 1").Scan(&roomID); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	savePass := func(claims qrpass.Claims) error {
		return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			return createQRPass(ctx, tx, userID, claims)
		})
	}
	createPass := func() qrpass.Claims {
		t.Helper()
		claims := qrpass.Claims{RoomID: roomID, IssuedAt: now}
		rand.Read(claims.ID[:])
		if err := savePass(claims); err != nil {
			t.Fatal(err)
		}
		return claims
	}
	readPass := func(id [16]byte) QRPass {
		t.Helper()
		pass, err := store.getQRPass(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return pass
	}
	consume := func(id [16]byte, at time.Time) error {
		return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			return markQRPassUsed(ctx, tx, id, at)
		})
	}

	claims := createPass()
	pass := readPass(claims.ID)
	if pass.ID != claims.ID || pass.UserID != userID || pass.RoomID != roomID ||
		!pass.IssuedAt.Equal(now) || !pass.ExpiresAt.Equal(claims.ExpiresAt()) ||
		pass.UsedAt != nil || pass.RevokedAt != nil {
		t.Fatalf("unexpected stored pass: %+v", pass)
	}
	if err := savePass(claims); err == nil {
		t.Fatal("duplicate pass ID was accepted")
	}
	if _, err := store.getQRPass(ctx, [16]byte{}); !errors.Is(err, errQRPassNotFound) {
		t.Fatalf("missing pass: %v", err)
	}

	// A failed entry transaction must leave the pass available.
	entryFailed := errors.New("entry failed")
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if err := markQRPassUsed(ctx, tx, claims.ID, now); err != nil {
			return err
		}
		return entryFailed
	})
	if !errors.Is(err, entryFailed) || readPass(claims.ID).UsedAt != nil {
		t.Fatal("rolling back entry did not restore the pass")
	}

	if err := consume(claims.ID, now); err != nil {
		t.Fatal(err)
	}
	if used := readPass(claims.ID).UsedAt; used == nil || !used.Equal(now) {
		t.Fatal("pass use was not saved")
	}
	if err := consume(claims.ID, now); !errors.Is(err, errQRPassUnavailable) {
		t.Fatalf("second use: %v", err)
	}
	if err := store.revokeQRPass(ctx, userID, roomID, claims.ID, now); !errors.Is(err, errQRPassUnavailable) {
		t.Fatalf("revoking a used pass: %v", err)
	}

	revoked := createPass()
	if err := store.revokeQRPass(ctx, userID, roomID, revoked.ID, now); err != nil {
		t.Fatal(err)
	}
	if at := readPass(revoked.ID).RevokedAt; at == nil || !at.Equal(now) {
		t.Fatal("pass revocation was not saved")
	}
	if err := consume(revoked.ID, now); !errors.Is(err, errQRPassUnavailable) {
		t.Fatalf("using a revoked pass: %v", err)
	}
	if err := store.revokeQRPass(ctx, userID, roomID, revoked.ID, now); !errors.Is(err, errQRPassUnavailable) {
		t.Fatalf("revoking a revoked pass: %v", err)
	}

	expired := createPass()
	if err := consume(expired.ID, expired.ExpiresAt()); !errors.Is(err, errQRPassUnavailable) {
		t.Fatalf("using an expired pass: %v", err)
	}
	if err := store.revokeQRPass(ctx, userID, roomID, expired.ID, expired.ExpiresAt()); !errors.Is(err, errQRPassUnavailable) {
		t.Fatalf("revoking an expired pass: %v", err)
	}
	if err := consume(expired.ID, now.Add(-time.Millisecond)); !errors.Is(err, errQRPassUnavailable) {
		t.Fatalf("using a pass before issuance: %v", err)
	}
}
