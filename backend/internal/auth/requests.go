package auth

import (
	"context"
	"errors"
	"time"
)

var (
	errForbidden       = errors.New("forbidden")
	errRequestConflict = errors.New("request already submitted or decided")
	errRequestNotFound = errors.New("request not found")
	errInvalidDecision = errors.New("invalid request decision")
)

type EmployeeRequest struct {
	ID        int64      `json:"id"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"createdAt"`
	DecidedAt *time.Time `json:"decidedAt"`
}

type AdminRequest struct {
	EmployeeRequest
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (s *Service) requireRole(ctx context.Context, token, role string) (User, error) {
	user, err := s.currentUser(ctx, token)
	if err != nil {
		return User{}, err
	}
	if user.Role != role {
		return User{}, errForbidden
	}
	return user, nil
}

func (s *Service) getRequest(ctx context.Context, token string) (*EmployeeRequest, error) {
	user, err := s.currentUser(ctx, token)
	if err != nil {
		return nil, err
	}
	return s.store.getEmployeeRequest(ctx, user.ID)
}

func (s *Service) submitRequest(ctx context.Context, token string) (EmployeeRequest, error) {
	user, err := s.requireRole(ctx, token, "guest")
	if err != nil {
		return EmployeeRequest{}, err
	}
	return s.store.createEmployeeRequest(ctx, user.ID)
}

func (s *Service) listUsers(ctx context.Context, token string) ([]User, error) {
	if _, err := s.requireRole(ctx, token, "admin"); err != nil {
		return nil, err
	}
	return s.store.listUsers(ctx)
}

func (s *Service) listRequests(ctx context.Context, token string) ([]AdminRequest, error) {
	if _, err := s.requireRole(ctx, token, "admin"); err != nil {
		return nil, err
	}
	return s.store.listEmployeeRequests(ctx)
}

func (s *Service) decideRequest(ctx context.Context, token string, id int64, status string) (EmployeeRequest, error) {
	admin, err := s.requireRole(ctx, token, "admin")
	if err != nil {
		return EmployeeRequest{}, err
	}
	if id < 1 || (status != "approved" && status != "rejected") {
		return EmployeeRequest{}, errInvalidDecision
	}
	return s.store.decideEmployeeRequest(ctx, id, admin.ID, status)
}
