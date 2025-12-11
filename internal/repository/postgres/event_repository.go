package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"audit_service/internal/domain/models"
)

var ErrUnknownEventType = errors.New("unknown event type")

type EventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

func (r *EventRepository) Create(ctx context.Context, req *models.CreateEventRequest) (int64, error) {
	userID, err := r.getOrCreateUser(ctx, req.User)
	if err != nil {
		return 0, fmt.Errorf("failed to get or create user: %w", err)
	}

	eventTypeID, err := r.getEventTypeID(ctx, req.EventType)
	if err != nil {
		return 0, err
	}

	serverID, err := r.getOrCreateServer(ctx, req.ServerAddress)
	if err != nil {
		return 0, fmt.Errorf("failed to get or create server: %w", err)
	}

	query := `
		INSERT INTO events (timestamp, user_id, event_type_id, server_id, info)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	var eventID int64
	err = r.pool.QueryRow(ctx, query,
		req.Timestamp,
		userID,
		eventTypeID,
		serverID,
		req.Info,
	).Scan(&eventID)
	if err != nil {
		return 0, fmt.Errorf("failed to create event: %w", err)
	}

	return eventID, nil
}

func (r *EventRepository) GetByID(ctx context.Context, id int64) (*models.Event, error) {
	query := `
		SELECT 
			e.id,
			e.timestamp,
			u.login,
			et.name,
			s.address,
			e.info,
			e.created_at
		FROM events e
		JOIN users u ON e.user_id = u.id
		JOIN event_types et ON e.event_type_id = et.id
		JOIN servers s ON e.server_id = s.id
		WHERE e.id = $1
	`

	var event models.Event
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&event.ID,
		&event.Timestamp,
		&event.User,
		&event.EventType,
		&event.ServerAddress,
		&event.Info,
		&event.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get event: %w", err)
	}

	return &event, nil
}

func (r *EventRepository) GetList(ctx context.Context, req *models.QueryEventsRequest) ([]*models.Event, int64, error) {
	baseQuery := `
		FROM events e
		JOIN users u ON e.user_id = u.id
		JOIN event_types et ON e.event_type_id = et.id
		JOIN servers s ON e.server_id = s.id
		WHERE 1=1
	`

	var conditions []string
	var args []interface{}
	argNum := 1

	if req.TS != nil {
		conditions = append(conditions, fmt.Sprintf("e.timestamp = $%d", argNum))
		args = append(args, *req.TS)
		argNum++
	} else {
		if req.TSStart != nil {
			conditions = append(conditions, fmt.Sprintf("e.timestamp >= $%d", argNum))
			args = append(args, *req.TSStart)
			argNum++
		}
		if req.TSEnd != nil {
			conditions = append(conditions, fmt.Sprintf("e.timestamp <= $%d", argNum))
			args = append(args, *req.TSEnd)
			argNum++
		}
	}

	if len(req.User) > 0 {
		conditions = append(conditions, fmt.Sprintf("u.login = ANY($%d)", argNum))
		args = append(args, req.User)
		argNum++
	}

	if len(req.EventType) > 0 {
		conditions = append(conditions, fmt.Sprintf("et.name = ANY($%d)", argNum))
		args = append(args, req.EventType)
		argNum++
	}

	if len(req.ServerAddress) > 0 {
		conditions = append(conditions, fmt.Sprintf("s.address = ANY($%d)", argNum))
		args = append(args, req.ServerAddress)
		argNum++
	}

	if req.ResourceType != nil {
		conditions = append(conditions, fmt.Sprintf("e.info->>'resource_type' = $%d", argNum))
		args = append(args, *req.ResourceType)
		argNum++
	}

	if req.ResourceID != nil {
		conditions = append(conditions, fmt.Sprintf("e.info->>'resource_id' = $%d", argNum))
		args = append(args, *req.ResourceID)
		argNum++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " AND " + strings.Join(conditions, " AND ")
	}

	countQuery := "SELECT COUNT(*) " + baseQuery + whereClause
	var total int64
	err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count events: %w", err)
	}

	offset := (req.Page - 1) * req.Limit
	selectQuery := fmt.Sprintf(`
		SELECT 
			e.id,
			e.timestamp,
			u.login,
			et.name,
			s.address,
			e.info,
			e.created_at
		%s%s
		ORDER BY e.timestamp DESC
		LIMIT $%d OFFSET $%d
	`, baseQuery, whereClause, argNum, argNum+1)

	args = append(args, req.Limit, offset)

	rows, err := r.pool.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query events: %w", err)
	}
	defer rows.Close()

	var events []*models.Event
	for rows.Next() {
		var event models.Event
		var infoBytes []byte
		err := rows.Scan(
			&event.ID,
			&event.Timestamp,
			&event.User,
			&event.EventType,
			&event.ServerAddress,
			&infoBytes,
			&event.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan event: %w", err)
		}
		event.Info = json.RawMessage(infoBytes)
		events = append(events, &event)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating events: %w", err)
	}

	return events, total, nil
}

func (r *EventRepository) getOrCreateUser(ctx context.Context, login string) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, "SELECT id FROM users WHERE login = $1", login).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != pgx.ErrNoRows {
		return 0, err
	}

	err = r.pool.QueryRow(ctx,
		"INSERT INTO users (login, name) VALUES ($1, $1) ON CONFLICT (login) DO UPDATE SET login = EXCLUDED.login RETURNING id",
		login,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *EventRepository) getEventTypeID(ctx context.Context, name string) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, "SELECT id FROM event_types WHERE name = $1", name).Scan(&id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, fmt.Errorf("%w: %s", ErrUnknownEventType, name)
		}
		return 0, err
	}
	return id, nil
}

func (r *EventRepository) getOrCreateServer(ctx context.Context, address string) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, "SELECT id FROM servers WHERE address = $1", address).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != pgx.ErrNoRows {
		return 0, err
	}

	err = r.pool.QueryRow(ctx,
		"INSERT INTO servers (address) VALUES ($1) ON CONFLICT (address) DO UPDATE SET address = EXCLUDED.address RETURNING id",
		address,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}
