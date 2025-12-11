package service

import (
	"context"
	"fmt"

	"audit_service/internal/domain/models"
)

type EventRepository interface {
	Create(ctx context.Context, req *models.CreateEventRequest) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Event, error)
	GetList(ctx context.Context, req *models.QueryEventsRequest) ([]*models.Event, int64, error)
}

type EventService struct {
	repo EventRepository
}

func NewEventService(repo EventRepository) *EventService {
	return &EventService{repo: repo}
}

func (s *EventService) CreateEvent(ctx context.Context, req *models.CreateEventRequest) (*models.CreateEventResponse, error) {
	eventID, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create event: %w", err)
	}

	return &models.CreateEventResponse{
		Status:  "success",
		EventID: eventID,
	}, nil
}

func (s *EventService) GetEventByID(ctx context.Context, id int64) (*models.Event, error) {
	event, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get event: %w", err)
	}
	return event, nil
}

func (s *EventService) GetEventsList(ctx context.Context, req *models.QueryEventsRequest) (*models.QueryEventsResponse, error) {
	if req.Limit <= 0 {
		req.Limit = 100
	}
	if req.Limit > 1000 {
		req.Limit = 1000
	}
	if req.Page <= 0 {
		req.Page = 1
	}

	events, total, err := s.repo.GetList(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to query events: %w", err)
	}

	if events == nil {
		events = []*models.Event{}
	}

	return &models.QueryEventsResponse{
		Total:  total,
		Page:   req.Page,
		Limit:  req.Limit,
		Events: events,
	}, nil
}
