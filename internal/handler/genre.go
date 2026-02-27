package handler

import (
	"net/http"

	"github.com/glinharesb/cine-catalog/internal/domain"
	"github.com/glinharesb/cine-catalog/internal/service"
)

// GenreHandler handles HTTP requests for genres.
type GenreHandler struct {
	svc *service.GenreService
}

func (h *GenreHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateGenreRequest
	if err := decodeJSON(r, &req); err != nil {
		mapError(w, err)
		return
	}

	genre, err := h.svc.Create(r.Context(), req)
	if err != nil {
		mapError(w, err)
		return
	}

	respond(w, http.StatusCreated, genre)
}

func (h *GenreHandler) List(w http.ResponseWriter, r *http.Request) {
	genres, err := h.svc.List(r.Context())
	if err != nil {
		mapError(w, err)
		return
	}

	respond(w, http.StatusOK, genres)
}
