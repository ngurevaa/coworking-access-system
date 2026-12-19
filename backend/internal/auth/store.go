package auth

import (
	"context"
	_ "embed"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

var errUserNotFound = errors.New("user not found")

type PostgresStore struct{ db *pgxpool.Pool }

func NewPostgresStore(db *pgxpool.Pool) PostgresStore {
	return PostgresStore{db: db}
}

type credentials struct {
	user         User
	passwordHash passwordHash
	active       bool
}

func Migrate(ctx context.Context, db *pgxpool.Pool) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(45712001)"); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, schema, pgx.QueryExecModeSimpleProtocol)
		return err
	})
}

func (s PostgresStore) createUser(ctx context.Context, email, name string, hash passwordHash, role string) error {
	result, err := s.db.Exec(ctx, `
  INSERT INTO users (email, name, password_hash, role) VALUES ($1, $2, $3, $4)
  ON CONFLICT (email) DO NOTHING
 `, email, name, string(hash), role)
	if err == nil && result.RowsAffected() == 0 {
		return errEmailTaken
	}
	return err
}

func (s PostgresStore) credentials(ctx context.Context, email string) (credentials, error) {
	var account credentials
	var hash string
	err := s.db.QueryRow(ctx, "SELECT id, email, name, role, password_hash, active FROM users WHERE email = $1", email).
		Scan(&account.user.ID, &account.user.Email, &account.user.Name, &account.user.Role, &hash, &account.active)
	if errors.Is(err, pgx.ErrNoRows) {
		return credentials{}, errUserNotFound
	}
	account.passwordHash = passwordHash(hash)
	return account, err
}

func (s PostgresStore) replaceSession(ctx context.Context, userID int64, previous, digest []byte) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "DELETE FROM sessions WHERE expires_at <= now()"); err != nil {
			return err
		}
		if previous != nil {
			if _, err := tx.Exec(ctx, "DELETE FROM sessions WHERE token_hash = $1", previous); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO sessions (token_hash, user_id, expires_at)
			VALUES ($1, $2, now() + make_interval(secs => $3))
		`, digest, userID, sessionTTL.Seconds())
		return err
	})
}

func (s PostgresStore) sessionUser(ctx context.Context, digest []byte) (User, error) {
	var user User
	err := s.db.QueryRow(ctx, `
		SELECT u.id, u.email, u.name, u.role
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND u.active
	`, digest).Scan(&user.ID, &user.Email, &user.Name, &user.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, errUnauthenticated
	}
	return user, err
}

func (s PostgresStore) deleteSession(ctx context.Context, digest []byte) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var userID int64
		err := tx.QueryRow(ctx, `
			SELECT u.id FROM users u JOIN sessions s ON s.user_id = u.id
			WHERE s.token_hash = $1 FOR UPDATE OF u
		`, digest).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		result, err := tx.Exec(ctx, "DELETE FROM sessions WHERE token_hash = $1", digest)
		if err != nil || result.RowsAffected() == 0 {
			return err
		}
		return revokeUserQRPasses(ctx, tx, userID, time.Now())
	})
}
