package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"audit_service/internal/domain/models"
)

// mockEventRepository implements EventRepository for testing.
type mockEventRepository struct {
	events map[int64]*models.Event
	nextID int64
}

func newMockRepository() *mockEventRepository {
	return &mockEventRepository{
		events: make(map[int64]*models.Event),
		nextID: 1,
	}
}

func (m *mockEventRepository) Create(ctx context.Context, req *models.CreateEventRequest) (int64, error) {
	id := m.nextID
	m.nextID++
	m.events[id] = &models.Event{
		ID:            id,
		Timestamp:     req.Timestamp,
		User:          req.User,
		EventType:     req.EventType,
		ServerAddress: req.ServerAddress,
		Info:          req.Info,
	}
	return id, nil
}

func (m *mockEventRepository) GetByID(ctx context.Context, id int64) (*models.Event, error) {
	event, ok := m.events[id]
	if !ok {
		return nil, nil
	}
	return event, nil
}

func (m *mockEventRepository) GetList(ctx context.Context, req *models.QueryEventsRequest) ([]*models.Event, int64, error) {
	var result []*models.Event
	for _, e := range m.events {
		result = append(result, e)
	}
	return result, int64(len(result)), nil
}

func TestCreateEvent_Success(t *testing.T) {
	repo := newMockRepository()
	svc := NewEventService(repo)

	ctx := context.Background()
	req := &models.CreateEventRequest{
		Timestamp:     time.Now(),
		User:          "testuser",
		EventType:     "CREATE",
		ServerAddress: "192.168.1.1:8080",
		Info:          json.RawMessage(`{"resource_type": "document", "resource_id": "doc-1"}`),
	}

	resp, err := svc.CreateEvent(ctx, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Status != "success" {
		t.Errorf("expected status 'success', got '%s'", resp.Status)
	}

	if resp.EventID == 0 {
		t.Error("expected non-zero event ID")
	}

	if len(repo.events) != 1 {
		t.Errorf("expected 1 event in repository, got %d", len(repo.events))
	}
}

func TestGetEventByID_Found(t *testing.T) {
	repo := newMockRepository()
	svc := NewEventService(repo)

	// Add event to repository
	repo.events[12345] = &models.Event{
		ID:        12345,
		Timestamp: time.Now(),
		User:      "testuser",
		EventType: "CREATE",
	}

	ctx := context.Background()
	result, err := svc.GetEventByID(ctx, 12345)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == nil {
		t.Fatal("expected event, got nil")
	}

	if result.ID != 12345 {
		t.Errorf("expected ID 12345, got %d", result.ID)
	}
}

func TestGetEventByID_NotFound(t *testing.T) {
	repo := newMockRepository()
	svc := NewEventService(repo)

	ctx := context.Background()
	result, err := svc.GetEventByID(ctx, 99999)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != nil {
		t.Errorf("expected nil for non-existent event, got %+v", result)
	}
}

func TestGetEventsList(t *testing.T) {
	repo := newMockRepository()
	svc := NewEventService(repo)

	// Add some events
	repo.events[1] = &models.Event{ID: 1}
	repo.events[2] = &models.Event{ID: 2}

	ctx := context.Background()
	req := &models.QueryEventsRequest{
		Limit: 10,
		Page:  1,
	}

	result, err := svc.GetEventsList(ctx, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Total != 2 {
		t.Errorf("expected total 2, got %d", result.Total)
	}

	if len(result.Events) != 2 {
		t.Errorf("expected 2 events, got %d", len(result.Events))
	}
}

func TestGetEventsList_DefaultPagination(t *testing.T) {
	repo := newMockRepository()
	svc := NewEventService(repo)

	ctx := context.Background()
	req := &models.QueryEventsRequest{
		Limit: 0, // Should default to 100
		Page:  0, // Should default to 1
	}

	result, err := svc.GetEventsList(ctx, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Limit != 100 {
		t.Errorf("expected limit 100, got %d", result.Limit)
	}

	if result.Page != 1 {
		t.Errorf("expected page 1, got %d", result.Page)
	}
}

func TestGetEventsList_MaxLimit(t *testing.T) {
	repo := newMockRepository()
	svc := NewEventService(repo)

	ctx := context.Background()
	req := &models.QueryEventsRequest{
		Limit: 5000, // Should be capped to 1000
		Page:  1,
	}

	result, err := svc.GetEventsList(ctx, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Limit != 1000 {
		t.Errorf("expected limit 1000, got %d", result.Limit)
	}
}
