package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/glinharesb/cine-catalog/internal/cache"
	"github.com/glinharesb/cine-catalog/internal/domain"
	"github.com/glinharesb/cine-catalog/internal/metrics"
	"github.com/glinharesb/cine-catalog/internal/service"
)

type mockEpisodeRepo struct {
	episodes map[uuid.UUID]domain.Episode
}

func newMockEpisodeRepo() *mockEpisodeRepo {
	return &mockEpisodeRepo{episodes: make(map[uuid.UUID]domain.Episode)}
}

func (m *mockEpisodeRepo) Create(_ context.Context, titleID uuid.UUID, req domain.CreateEpisodeRequest) (domain.Episode, error) {
	ep := domain.Episode{
		ID:          uuid.New(),
		TitleID:     titleID,
		Season:      req.Season,
		Number:      req.Number,
		Name:        req.Name,
		DurationMin: req.DurationMin,
		AirDate:     req.AirDate,
		CreatedAt:   time.Now(),
	}
	m.episodes[ep.ID] = ep
	return ep, nil
}

func (m *mockEpisodeRepo) Get(_ context.Context, titleID, episodeID uuid.UUID) (domain.Episode, error) {
	ep, ok := m.episodes[episodeID]
	if !ok || ep.TitleID != titleID {
		return domain.Episode{}, domain.ErrNotFound
	}
	return ep, nil
}

func (m *mockEpisodeRepo) List(_ context.Context, titleID uuid.UUID, season int) ([]domain.Episode, error) {
	var result []domain.Episode
	for _, ep := range m.episodes {
		if ep.TitleID == titleID {
			if season == 0 || ep.Season == season {
				result = append(result, ep)
			}
		}
	}
	if result == nil {
		result = []domain.Episode{}
	}
	return result, nil
}

func (m *mockEpisodeRepo) Update(_ context.Context, titleID, episodeID uuid.UUID, req domain.UpdateEpisodeRequest) (domain.Episode, error) {
	ep, ok := m.episodes[episodeID]
	if !ok || ep.TitleID != titleID {
		return domain.Episode{}, domain.ErrNotFound
	}
	if req.Name != nil {
		ep.Name = *req.Name
	}
	m.episodes[episodeID] = ep
	return ep, nil
}

func (m *mockEpisodeRepo) Delete(_ context.Context, titleID, episodeID uuid.UUID) error {
	ep, ok := m.episodes[episodeID]
	if !ok || ep.TitleID != titleID {
		return domain.ErrNotFound
	}
	delete(m.episodes, episodeID)
	return nil
}

func setupEpisodeRouter() (http.Handler, uuid.UUID) {
	titleRepo := newMockTitleRepo()
	episodeRepo := newMockEpisodeRepo()
	c := cache.NewMemoryCache()

	titleSvc := service.NewTitleService(titleRepo, c, time.Minute)
	episodeSvc := service.NewEpisodeService(episodeRepo, c, time.Minute)
	m := metrics.New()

	h := New(titleSvc, episodeSvc, nil, m,
		func() error { return nil },
		func() error { return nil },
	)

	titleID := uuid.New()
	return h.Router(), titleID
}

func TestEpisodeHandler_CreateAndGet(t *testing.T) {
	router, titleID := setupEpisodeRouter()

	body := `{"season":1,"number":1,"name":"Pilot","duration_min":45,"air_date":"2020-01-15T00:00:00Z"}`
	req := httptest.NewRequest("POST", "/v1/titles/"+titleID.String()+"/episodes", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Create: got status %d, want %d. Body: %s", rr.Code, http.StatusCreated, rr.Body.String())
	}

	var created domain.Episode
	json.NewDecoder(rr.Body).Decode(&created)

	if created.Name != "Pilot" {
		t.Errorf("got name %q, want %q", created.Name, "Pilot")
	}

	// GET
	req = httptest.NewRequest("GET", "/v1/titles/"+titleID.String()+"/episodes/"+created.ID.String(), nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Get: got status %d, want %d", rr.Code, http.StatusOK)
	}
}

func TestEpisodeHandler_List(t *testing.T) {
	router, titleID := setupEpisodeRouter()

	req := httptest.NewRequest("GET", "/v1/titles/"+titleID.String()+"/episodes", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("List: got status %d, want %d", rr.Code, http.StatusOK)
	}
}

func TestEpisodeHandler_Create_InvalidBody(t *testing.T) {
	router, titleID := setupEpisodeRouter()

	req := httptest.NewRequest("POST", "/v1/titles/"+titleID.String()+"/episodes", bytes.NewBufferString(`{}`))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusBadRequest)
	}
}
