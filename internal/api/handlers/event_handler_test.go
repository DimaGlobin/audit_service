package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"audit_service/internal/domain/models"
)

// mockEventService implements EventService interface for testing.
type mockEventService struct {
	events   map[int64]*models.Event
	nextID   int64
}

func newMockEventService() *mockEventService {
	return &mockEventService{
		events: make(map[int64]*models.Event),
		nextID: 1,
	}
}

func (m *mockEventService) CreateEvent(ctx context.Context, req *models.CreateEventRequest) (*models.CreateEventResponse, error) {
	eventID := m.nextID
	m.nextID++
	m.events[eventID] = &models.Event{
		ID:            eventID,
		Timestamp:     req.Timestamp,
		User:          req.User,
		EventType:     req.EventType,
		ServerAddress: req.ServerAddress,
		Info:          req.Info,
	}
	return &models.CreateEventResponse{
		Status:  "success",
		EventID: eventID,
	}, nil
}

func (m *mockEventService) GetEventByID(ctx context.Context, id int64) (*models.Event, error) {
	event, ok := m.events[id]
	if !ok {
		return nil, nil
	}
	return event, nil
}

func (m *mockEventService) GetEventsList(ctx context.Context, req *models.QueryEventsRequest) (*models.QueryEventsResponse, error) {
	var events []*models.Event
	for _, e := range m.events {
		events = append(events, e)
	}
	return &models.QueryEventsResponse{
		Total:  int64(len(events)),
		Page:   req.Page,
		Limit:  req.Limit,
		Events: events,
	}, nil
}

func newTestHandler(svc *mockEventService) *EventHandler {
	return NewEventHandler(svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestCreateEvent_Handler_Success(t *testing.T) {
	svc := newMockEventService()
	handler := newTestHandler(svc)

	body := map[string]interface{}{
		"timestamp":      time.Now().Format(time.RFC3339),
		"user":           "testuser",
		"event_type":     "CREATE",
		"server_address": "192.168.1.1:8080",
		"info":           map[string]string{"resource_type": "document"},
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/audit/event", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.CreateEvent(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	var resp models.CreateEventResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Status != "success" {
		t.Errorf("expected status 'success', got '%s'", resp.Status)
	}

	if resp.EventID == 0 {
		t.Error("expected non-zero event ID")
	}
}

func TestCreateEvent_Handler_MissingFields(t *testing.T) {
	testCases := []struct {
		name    string
		body    map[string]interface{}
		details string
	}{
		{
			name: "missing user",
			body: map[string]interface{}{
				"timestamp":      time.Now().Format(time.RFC3339),
				"event_type":     "CREATE",
				"server_address": "192.168.1.1:8080",
				"info":           map[string]string{},
			},
			details: "Field 'user' is required",
		},
		{
			name: "missing event_type",
			body: map[string]interface{}{
				"timestamp":      time.Now().Format(time.RFC3339),
				"user":           "testuser",
				"server_address": "192.168.1.1:8080",
				"info":           map[string]string{},
			},
			details: "Field 'event_type' is required",
		},
		{
			name: "missing server_address",
			body: map[string]interface{}{
				"timestamp":  time.Now().Format(time.RFC3339),
				"user":       "testuser",
				"event_type": "CREATE",
				"info":       map[string]string{},
			},
			details: "Field 'server_address' is required",
		},
		{
			name: "missing info",
			body: map[string]interface{}{
				"timestamp":      time.Now().Format(time.RFC3339),
				"user":           "testuser",
				"event_type":     "CREATE",
				"server_address": "192.168.1.1:8080",
			},
			details: "Field 'info' is required",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			svc := newMockEventService()
			handler := newTestHandler(svc)

			bodyBytes, _ := json.Marshal(tc.body)
			req := httptest.NewRequest(http.MethodPost, "/audit/event", bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			handler.CreateEvent(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
			}

			var resp models.ErrorResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if resp.Details != tc.details {
				t.Errorf("expected details '%s', got '%s'", tc.details, resp.Details)
			}
		})
	}
}

func TestCreateEvent_Handler_InvalidJSON(t *testing.T) {
	svc := newMockEventService()
	handler := newTestHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/audit/event", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.CreateEvent(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestGetEventByID_Handler_Success(t *testing.T) {
	svc := newMockEventService()
	svc.events[123] = &models.Event{
		ID:            123,
		Timestamp:     time.Now(),
		User:          "testuser",
		EventType:     "CREATE",
		ServerAddress: "192.168.1.1:8080",
		Info:          json.RawMessage(`{}`),
	}
	handler := newTestHandler(svc)

	r := chi.NewRouter()
	r.Get("/audit/event/{id}", handler.GetEventByID)

	req := httptest.NewRequest(http.MethodGet, "/audit/event/123", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var event models.Event
	if err := json.NewDecoder(rec.Body).Decode(&event); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if event.ID != 123 {
		t.Errorf("expected event ID 123, got %d", event.ID)
	}
}

func TestGetEventByID_Handler_NotFound(t *testing.T) {
	svc := newMockEventService()
	handler := newTestHandler(svc)

	r := chi.NewRouter()
	r.Get("/audit/event/{id}", handler.GetEventByID)

	req := httptest.NewRequest(http.MethodGet, "/audit/event/999", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestGetEventByID_Handler_InvalidID(t *testing.T) {
	svc := newMockEventService()
	handler := newTestHandler(svc)

	r := chi.NewRouter()
	r.Get("/audit/event/{id}", handler.GetEventByID)

	req := httptest.NewRequest(http.MethodGet, "/audit/event/invalid", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestGetEventsList_Handler_Success(t *testing.T) {
	svc := newMockEventService()
	svc.events[1] = &models.Event{ID: 1, User: "user1", EventType: "CREATE"}
	svc.events[2] = &models.Event{ID: 2, User: "user2", EventType: "UPDATE"}
	handler := newTestHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/audit/events", nil)
	rec := httptest.NewRecorder()

	handler.GetEventsList(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var resp models.QueryEventsResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Total != 2 {
		t.Errorf("expected total 2, got %d", resp.Total)
	}
}

func TestGetEventsList_Handler_WithFilters(t *testing.T) {
	svc := newMockEventService()
	svc.events[1] = &models.Event{ID: 1, User: "user1", EventType: "CREATE"}
	handler := newTestHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/audit/events?user=user1&event_type=CREATE&limit=50&page=1", nil)
	rec := httptest.NewRecorder()

	handler.GetEventsList(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var resp models.QueryEventsResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Limit != 50 {
		t.Errorf("expected limit 50, got %d", resp.Limit)
	}

	if resp.Page != 1 {
		t.Errorf("expected page 1, got %d", resp.Page)
	}
}

func TestGetEventsList_Handler_InvalidLimit(t *testing.T) {
	svc := newMockEventService()
	handler := newTestHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/audit/events?limit=invalid", nil)
	rec := httptest.NewRecorder()

	handler.GetEventsList(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestGetEventsList_Handler_InvalidPage(t *testing.T) {
	svc := newMockEventService()
	handler := newTestHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/audit/events?page=0", nil)
	rec := httptest.NewRecorder()

	handler.GetEventsList(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}
