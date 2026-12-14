package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (s PostgresStore) getEmployeeRequest(ctx context.Context, userID int64) (*EmployeeRequest, error) {
	var request EmployeeRequest
	err := s.db.QueryRow(ctx, `
  SELECT id, status, created_at, decided_at FROM employee_requests WHERE user_id = $1
 `, userID).Scan(&request.ID, &request.Status, &request.CreatedAt, &request.DecidedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &request, err
}

func (s PostgresStore) createEmployeeRequest(ctx context.Context, userID int64) (EmployeeRequest, error) {
	var request EmployeeRequest
	err := s.db.QueryRow(ctx, `
  INSERT INTO employee_requests (user_id) VALUES ($1)
  ON CONFLICT (user_id) DO NOTHING
  RETURNING id, status, created_at, decided_at
 `, userID).Scan(&request.ID, &request.Status, &request.CreatedAt, &request.DecidedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return EmployeeRequest{}, errRequestConflict
	}
	return request, err
}

func (s PostgresStore) listUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.Query(ctx, "SELECT id, email, name, role FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[User])
}

func (s PostgresStore) listEmployeeRequests(ctx context.Context) ([]AdminRequest, error) {
	rows, err := s.db.Query(ctx, `
  SELECT r.id, r.status, r.created_at, r.decided_at, u.name, u.email
  FROM employee_requests r JOIN users u ON u.id = r.user_id
  ORDER BY (r.status = 'pending') DESC, r.id DESC
 `)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AdminRequest])
}

func (s PostgresStore) decideEmployeeRequest(ctx context.Context, id, adminID int64, status string) (EmployeeRequest, error) {
	var request EmployeeRequest
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var userID int64
		err := tx.QueryRow(ctx, `
   UPDATE employee_requests SET status = $2, decided_at = now(), decided_by = $3
   WHERE id = $1 AND status = 'pending'
   RETURNING user_id, id, status, created_at, decided_at
  `, id, status, adminID).Scan(&userID, &request.ID, &request.Status, &request.CreatedAt, &request.DecidedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			var exists bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM employee_requests WHERE id = $1)", id).Scan(&exists); err != nil {
				return err
			}
			if exists {
				return errRequestConflict
			}
			return errRequestNotFound
		}
		if err != nil || status != "approved" {
			return err
		}
		result, err := tx.Exec(ctx, "UPDATE users SET role = 'employee' WHERE id = $1 AND role = 'guest' AND active", userID)
		if err == nil && result.RowsAffected() == 0 {
			return errRequestConflict
		}
		return err
	})
	return request, err
}
