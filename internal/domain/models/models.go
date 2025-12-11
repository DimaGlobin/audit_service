package models

import (
	"encoding/json"
	"time"
)

type EventType struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type User struct {
	ID        int       `json:"id"`
	Login     string    `json:"login"`
	Name      string    `json:"name"`
	Email     *string   `json:"email,omitempty"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Server struct {
	ID          int       `json:"id"`
	Address     string    `json:"address"`
	Description *string   `json:"description,omitempty"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Event struct {
	ID            int64           `json:"event_id"`
	Timestamp     time.Time       `json:"timestamp"`
	User          string          `json:"user"`
	EventType     string          `json:"event_type"`
	ServerAddress string          `json:"server_address"`
	Info          json.RawMessage `json:"info"`
	CreatedAt     time.Time       `json:"created_at,omitempty"`
}

type CreateEventRequest struct {
	Timestamp     time.Time       `json:"timestamp"`
	User          string          `json:"user"`
	EventType     string          `json:"event_type"`
	ServerAddress string          `json:"server_address"`
	Info          json.RawMessage `json:"info"`
}

type CreateEventResponse struct {
	Status  string `json:"status"`
	EventID int64  `json:"event_id"`
}

type QueryEventsRequest struct {
	TSStart       *time.Time
	TSEnd         *time.Time
	TS            *time.Time
	User          []string
	EventType     []string
	ServerAddress []string
	ResourceType  *string
	ResourceID    *string
	Limit         int
	Page          int
}

type QueryEventsResponse struct {
	Total  int64    `json:"total"`
	Page   int      `json:"page"`
	Limit  int      `json:"limit"`
	Events []*Event `json:"events"`
}

type ErrorResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}
