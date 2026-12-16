package auth

import (
	"context"
	"errors"
	"time"
)

var (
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

func (s *Service) decideRequest(ctx context.Context, admin User, id int64, status string) (EmployeeRequest, error) {
	if id < 1 || (status != "approved" && status != "rejected") {
		return EmployeeRequest{}, errInvalidDecision
	}
	return s.store.decideEmployeeRequest(ctx, id, admin.ID, status)
}
