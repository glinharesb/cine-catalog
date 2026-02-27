package handler

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/glinharesb/cine-catalog/internal/domain"
	"github.com/glinharesb/cine-catalog/internal/service"
)

// TitleHandler handles HTTP requests for titles.
type TitleHandler struct {
	svc *service.TitleService
}

func (h *TitleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateTitleRequest
	if err := decodeJSON(r, &req); err != nil {
		mapError(w, err)
		return
	}

	title, err := h.svc.Create(r.Context(), req)
	if err != nil {
		mapError(w, err)
		return
	}

	respond(w, http.StatusCreated, title)
}

func (h *TitleHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "invalid title id")
		return
	}

	title, err := h.svc.Get(r.Context(), id)
	if err != nil {
		mapError(w, err)
		return
	}

	respond(w, http.StatusOK, title)
}

func (h *TitleHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := domain.ListTitlesFilter{
		Kind:    domain.TitleKind(q.Get("kind")),
		Genre:   q.Get("genre"),
		YearMin: queryInt(r, "year_min", 0),
		YearMax: queryInt(r, "year_max", 0),
		Search:  q.Get("search"),
		Page:    queryInt(r, "page", 1),
		PerPage: queryInt(r, "per_page", 20),
		Sort:    q.Get("sort"),
	}

	result, err := h.svc.List(r.Context(), filter)
	if err != nil {
		mapError(w, err)
		return
	}

	respond(w, http.StatusOK, result)
}

func (h *TitleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "invalid title id")
		return
	}

	var req domain.UpdateTitleRequest
	if err := decodeJSON(r, &req); err != nil {
		mapError(w, err)
		return
	}

	title, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		mapError(w, err)
		return
	}

	respond(w, http.StatusOK, title)
}

func (h *TitleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "invalid title id")
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
