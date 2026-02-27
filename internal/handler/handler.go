package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/glinharesb/cine-catalog/internal/domain"
	"github.com/glinharesb/cine-catalog/internal/metrics"
	"github.com/glinharesb/cine-catalog/internal/middleware"
	"github.com/glinharesb/cine-catalog/internal/service"
)

// Handler holds all HTTP handlers and their dependencies.
type Handler struct {
	Titles   *TitleHandler
	Episodes *EpisodeHandler
	Genres   *GenreHandler
	Health   *HealthHandler
	Metrics  *metrics.Metrics
}

// New creates a Handler with all sub-handlers.
func New(
	titleSvc *service.TitleService,
	episodeSvc *service.EpisodeService,
	genreSvc *service.GenreService,
	m *metrics.Metrics,
	dbPing func() error,
	cachePing func() error,
) *Handler {
	return &Handler{
		Titles:   &TitleHandler{svc: titleSvc},
		Episodes: &EpisodeHandler{svc: episodeSvc},
		Genres:   &GenreHandler{svc: genreSvc},
		Health:   &HealthHandler{dbPing: dbPing, cachePing: cachePing},
		Metrics:  m,
	}
}

// Router builds the HTTP router with all routes and middleware.
func (h *Handler) Router() http.Handler {
	mux := http.NewServeMux()

	// Titles
	mux.HandleFunc("GET /v1/titles", h.Titles.List)
	mux.HandleFunc("POST /v1/titles", h.Titles.Create)
	mux.HandleFunc("GET /v1/titles/{id}", h.Titles.Get)
	mux.HandleFunc("PUT /v1/titles/{id}", h.Titles.Update)
	mux.HandleFunc("DELETE /v1/titles/{id}", h.Titles.Delete)

	// Episodes
	mux.HandleFunc("GET /v1/titles/{id}/episodes", h.Episodes.List)
	mux.HandleFunc("POST /v1/titles/{id}/episodes", h.Episodes.Create)
	mux.HandleFunc("GET /v1/titles/{id}/episodes/{episode_id}", h.Episodes.Get)
	mux.HandleFunc("PUT /v1/titles/{id}/episodes/{episode_id}", h.Episodes.Update)
	mux.HandleFunc("DELETE /v1/titles/{id}/episodes/{episode_id}", h.Episodes.Delete)

	// Genres
	mux.HandleFunc("GET /v1/genres", h.Genres.List)
	mux.HandleFunc("POST /v1/genres", h.Genres.Create)

	// Operational
	mux.HandleFunc("GET /healthz", h.Health.Healthz)
	mux.HandleFunc("GET /readyz", h.Health.Readyz)
	mux.Handle("GET /metrics", promhttp.HandlerFor(h.Metrics.Registry, promhttp.HandlerOpts{}))

	// Apply middleware chain (outermost first).
	var handler http.Handler = mux
	handler = middleware.Metrics(h.Metrics)(handler)
	handler = middleware.Logging(handler)
	handler = middleware.RequestID(handler)
	handler = middleware.Recovery(handler)

	return handler
}

// JSON helpers

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func errorResponse(w http.ResponseWriter, status int, code, message string) {
	respond(w, status, errorEnvelope{
		Error: errorBody{Code: code, Message: message},
	})
}

func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}
	return nil
}

func mapError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		errorResponse(w, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrAlreadyExists):
		errorResponse(w, http.StatusConflict, "ALREADY_EXISTS", err.Error())
	case errors.Is(err, domain.ErrInvalidInput):
		errorResponse(w, http.StatusBadRequest, "INVALID_INPUT", err.Error())
	case errors.Is(err, domain.ErrKindMismatch):
		errorResponse(w, http.StatusBadRequest, "KIND_MISMATCH", "episodes can only be added to series")
	default:
		errorResponse(w, http.StatusInternalServerError, "INTERNAL", "internal server error")
	}
}

func queryInt(r *http.Request, key string, fallback int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
