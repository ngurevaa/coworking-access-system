
package auth

import (
	"context"
	"net/http"
	"strconv"
	"time"
)

type historyFilter struct {
	RoomID *int64
	From   *time.Time
	To     *time.Time
	Limit  int
	Offset int
}

const (
	defaultHistoryLimit = 50
	maxHistoryLimit     = 100
)

func parseHistoryFilter(r *http.Request) (historyFilter, bool) {
	q := r.URL.Query()

	filter := historyFilter{
		Limit: defaultHistoryLimit,
	}

	if value := q.Get("roomId"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 {
			return filter, false
		}
		filter.RoomID = &id
	}
	if value := q.Get("from"); value != "" {
		t, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return filter, false
		}
		filter.From = &t
	}
	if value := q.Get("to"); value != "" {
		t, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return filter, false
		}
		filter.To = &t
	}
	if filter.From != nil && filter.To != nil &&
		filter.From.After(*filter.To) {
		return filter, false
	}
	if value := q.Get("limit"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > maxHistoryLimit {
			return filter, false
		}
		filter.Limit = n
	}
	if value := q.Get("offset"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 0 {
			return filter, false
		}
		filter.Offset = n
	}

	return filter, true
}

func (s PostgresStore) historyVisits(
	ctx context.Context,
	user User,
	filter historyFilter,
) ([]RoomVisit, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, user_id, room_id, role_at_entry,
		       entered_at, exited_at
		FROM room_visits
		WHERE
			($1 = 'admin' OR user_id = $2)
			AND ($3::bigint IS NULL OR room_id = $3)
			AND ($4::timestamptz IS NULL OR entered_at >= $4)
			AND ($5::timestamptz IS NULL OR entered_at <= $5)
		ORDER BY entered_at DESC, id DESC
		LIMIT $6 OFFSET $7
	`,
		user.Role,
		user.ID,
		filter.RoomID,
		filter.From,
		filter.To,
		filter.Limit,
		filter.Offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]RoomVisit, 0)

	for rows.Next() {
		var visit RoomVisit

		if err := rows.Scan(
			&visit.ID,
			&visit.UserID,
			&visit.RoomID,
			&visit.RoleAtEntry,
			&visit.EnteredAt,
			&visit.ExitedAt,
		); err != nil {
			return nil, err
		}

		result = append(result, visit)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (s PostgresStore) historyAccessEvents(
	ctx context.Context,
	user User,
	filter historyFilter,
) ([]AccessEvent, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, user_id, room_id, event_type,
		       success, reason, created_at
		FROM access_events
		WHERE
			($1 = 'admin' OR user_id = $2)
			AND ($3::bigint IS NULL OR room_id = $3)
			AND ($4::timestamptz IS NULL OR created_at >= $4)
			AND ($5::timestamptz IS NULL OR created_at <= $5)
		ORDER BY created_at DESC, id DESC
		LIMIT $6 OFFSET $7
	`,
		user.Role,
		user.ID,
		filter.RoomID,
		filter.From,
		filter.To,
		filter.Limit,
		filter.Offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]AccessEvent, 0)

	for rows.Next() {
		var event AccessEvent

		if err := rows.Scan(
			&event.ID,
			&event.UserID,
			&event.RoomID,
			&event.EventType,
			&event.Success,
			&event.Reason,
			&event.CreatedAt,
		); err != nil {
			return nil, err
		}

		result = append(result, event)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
