package api

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"audit_service/internal/api/handlers"
	"audit_service/internal/api/middleware"
)

func NewRouter(eventService handlers.EventService, logger *slog.Logger) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Recoverer(logger))
	r.Use(middleware.Metrics)
	r.Use(middleware.Logging(logger))

	eventHandler := handlers.NewEventHandler(eventService, logger)
	statsHandler := handlers.NewStatsHandler()

	r.Route("/audit", func(r chi.Router) {
		r.Post("/event", eventHandler.CreateEvent)
		r.Get("/event/{id}", eventHandler.GetEventByID)
		r.Get("/events", eventHandler.GetEventsList)
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	r.Get("/stats", statsHandler.GetStats)
	r.Get("/live", statsHandler.Liveness)
	r.Get("/ready", statsHandler.Liveness)

	r.Handle("/metrics", promhttp.Handler())

	return r
}
