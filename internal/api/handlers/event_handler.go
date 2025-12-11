package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"audit_service/internal/domain/models"
)

type EventService interface {
	CreateEvent(ctx context.Context, req *models.CreateEventRequest) (*models.CreateEventResponse, error)
	GetEventByID(ctx context.Context, id int64) (*models.Event, error)
	GetEventsList(ctx context.Context, req *models.QueryEventsRequest) (*models.QueryEventsResponse, error)
}

type EventHandler struct {
	service EventService
	logger  *slog.Logger
}

func NewEventHandler(svc EventService, logger *slog.Logger) *EventHandler {
	return &EventHandler{
		service: svc,
		logger:  logger,
	}
}

func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var req models.CreateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if req.Timestamp.IsZero() {
		h.respondError(w, http.StatusBadRequest, "Invalid request", "Field 'timestamp' is required")
		return
	}
	if req.User == "" {
		h.respondError(w, http.StatusBadRequest, "Invalid request", "Field 'user' is required")
		return
	}
	if req.EventType == "" {
		h.respondError(w, http.StatusBadRequest, "Invalid request", "Field 'event_type' is required")
		return
	}
	if req.ServerAddress == "" {
		h.respondError(w, http.StatusBadRequest, "Invalid request", "Field 'server_address' is required")
		return
	}
	if req.Info == nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request", "Field 'info' is required")
		return
	}

	resp, err := h.service.CreateEvent(r.Context(), &req)
	if err != nil {
		h.logger.Error("failed to create event", "error", err)
		if strings.Contains(err.Error(), "unknown event type") {
			h.respondError(w, http.StatusBadRequest, "Invalid event type", err.Error())
			return
		}
		h.respondError(w, http.StatusInternalServerError, "Internal server error", "")
		return
	}

	h.respondJSON(w, http.StatusCreated, resp)
}

func (h *EventHandler) GetEventByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		h.respondError(w, http.StatusBadRequest, "Invalid request", "Event ID is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request", "Event ID must be a number")
		return
	}

	event, err := h.service.GetEventByID(r.Context(), id)
	if err != nil {
		h.logger.Error("failed to get event", "error", err, "id", id)
		h.respondError(w, http.StatusInternalServerError, "Internal server error", "")
		return
	}

	if event == nil {
		h.respondError(w, http.StatusNotFound, "Event not found", "Event with ID '"+idStr+"' does not exist")
		return
	}

	h.respondJSON(w, http.StatusOK, event)
}

func (h *EventHandler) GetEventsList(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	req := &models.QueryEventsRequest{
		Limit: 100,
		Page:  1,
	}

	if v := query.Get("ts_start"); v != "" {
		t, err := parseTimestamp(v)
		if err != nil {
			h.respondError(w, http.StatusBadRequest, "Invalid parameter", "Invalid ts_start format")
			return
		}
		req.TSStart = &t
	}

	if v := query.Get("ts_end"); v != "" {
		t, err := parseTimestamp(v)
		if err != nil {
			h.respondError(w, http.StatusBadRequest, "Invalid parameter", "Invalid ts_end format")
			return
		}
		req.TSEnd = &t
	}

	if v := query.Get("ts"); v != "" {
		if req.TSStart != nil || req.TSEnd != nil {
			h.respondError(w, http.StatusBadRequest, "Invalid parameter", "Cannot use 'ts' with 'ts_start' or 'ts_end'")
			return
		}
		t, err := parseTimestamp(v)
		if err != nil {
			h.respondError(w, http.StatusBadRequest, "Invalid parameter", "Invalid ts format")
			return
		}
		req.TS = &t
	}

	if v := query.Get("user"); v != "" {
		req.User = strings.Split(v, ",")
	}

	if v := query.Get("event_type"); v != "" {
		req.EventType = strings.Split(v, ",")
	}

	if v := query.Get("server_address"); v != "" {
		req.ServerAddress = strings.Split(v, ",")
	}

	if v := query.Get("resource_type"); v != "" {
		req.ResourceType = &v
	}

	if v := query.Get("resource_id"); v != "" {
		req.ResourceID = &v
	}

	if v := query.Get("limit"); v != "" {
		limit, err := strconv.Atoi(v)
		if err != nil || limit < 1 {
			h.respondError(w, http.StatusBadRequest, "Invalid parameter", "Invalid limit value")
			return
		}
		req.Limit = limit
	}

	if v := query.Get("page"); v != "" {
		page, err := strconv.Atoi(v)
		if err != nil || page < 1 {
			h.respondError(w, http.StatusBadRequest, "Invalid parameter", "Invalid page value")
			return
		}
		req.Page = page
	}

	resp, err := h.service.GetEventsList(r.Context(), req)
	if err != nil {
		h.logger.Error("failed to query events", "error", err)
		h.respondError(w, http.StatusInternalServerError, "Internal server error", "")
		return
	}

	h.respondJSON(w, http.StatusOK, resp)
}

func (h *EventHandler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("failed to encode response", "error", err)
	}
}

func (h *EventHandler) respondError(w http.ResponseWriter, status int, message, details string) {
	resp := models.ErrorResponse{
		Status:  "error",
		Message: message,
		Details: details,
	}
	h.respondJSON(w, status, resp)
}

func parseTimestamp(s string) (time.Time, error) {
	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05.000000",
		"2006-01-02 15:04:05",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			return t, nil
		}
	}

	return time.Time{}, &parseError{msg: "invalid timestamp format: " + s}
}

type parseError struct {
	msg string
}

func (e *parseError) Error() string {
	return e.msg
}
