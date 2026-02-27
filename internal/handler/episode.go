package handler

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/glinharesb/cine-catalog/internal/domain"
	"github.com/glinharesb/cine-catalog/internal/service"
)

// EpisodeHandler handles HTTP requests for episodes.
type EpisodeHandler struct {
	svc *service.EpisodeService
}

func (h *EpisodeHandler) Create(w http.ResponseWriter, r *http.Request) {
	titleID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "invalid title id")
		return
	}

	var req domain.CreateEpisodeRequest
	if err := decodeJSON(r, &req); err != nil {
		mapError(w, err)
		return
	}

	episode, err := h.svc.Create(r.Context(), titleID, req)
	if err != nil {
		mapError(w, err)
		return
	}

	respond(w, http.StatusCreated, episode)
}

func (h *EpisodeHandler) Get(w http.ResponseWriter, r *http.Request) {
	titleID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "invalid title id")
		return
	}

	episodeID, err := uuid.Parse(r.PathValue("episode_id"))
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "invalid episode id")
		return
	}

	episode, err := h.svc.Get(r.Context(), titleID, episodeID)
	if err != nil {
		mapError(w, err)
		return
	}

	respond(w, http.StatusOK, episode)
}

func (h *EpisodeHandler) List(w http.ResponseWriter, r *http.Request) {
	titleID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "invalid title id")
		return
	}

	season := queryInt(r, "season", 0)

	episodes, err := h.svc.List(r.Context(), titleID, season)
	if err != nil {
		mapError(w, err)
		return
	}

	respond(w, http.StatusOK, episodes)
}

func (h *EpisodeHandler) Update(w http.ResponseWriter, r *http.Request) {
	titleID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "invalid title id")
		return
	}

	episodeID, err := uuid.Parse(r.PathValue("episode_id"))
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "invalid episode id")
		return
	}

	var req domain.UpdateEpisodeRequest
	if err := decodeJSON(r, &req); err != nil {
		mapError(w, err)
		return
	}

	episode, err := h.svc.Update(r.Context(), titleID, episodeID, req)
	if err != nil {
		mapError(w, err)
		return
	}

	respond(w, http.StatusOK, episode)
}

func (h *EpisodeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	titleID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "invalid title id")
		return
	}

	episodeID, err := uuid.Parse(r.PathValue("episode_id"))
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "invalid episode id")
		return
	}

	if err := h.svc.Delete(r.Context(), titleID, episodeID); err != nil {
		mapError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
