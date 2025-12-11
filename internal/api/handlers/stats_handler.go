package handlers

import (
	"encoding/json"
	"net/http"

	"audit_service/internal/metrics"
)

type StatsHandler struct{}

func NewStatsHandler() *StatsHandler {
	return &StatsHandler{}
}

func (h *StatsHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats := metrics.GetStats()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(stats)
}

type ReadinessResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

type LivenessResponse struct {
	Status string `json:"status"`
}

func (h *StatsHandler) Liveness(w http.ResponseWriter, r *http.Request) {
	resp := LivenessResponse{Status: "ok"}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
