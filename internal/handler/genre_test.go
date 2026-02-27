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

type mockGenreRepo struct {
	genres []domain.Genre
}

func newMockGenreRepo() *mockGenreRepo {
	return &mockGenreRepo{}
}

func (m *mockGenreRepo) Create(_ context.Context, req domain.CreateGenreRequest) (domain.Genre, error) {
	g := domain.Genre{ID: uuid.New(), Name: req.Name, CreatedAt: time.Now()}
	m.genres = append(m.genres, g)
	return g, nil
}

func (m *mockGenreRepo) List(_ context.Context) ([]domain.Genre, error) {
	if m.genres == nil {
		return []domain.Genre{}, nil
	}
	return m.genres, nil
}

func setupGenreRouter() http.Handler {
	genreRepo := newMockGenreRepo()
	c := cache.NewMemoryCache()
	genreSvc := service.NewGenreService(genreRepo, c, time.Minute)
	m := metrics.New()

	h := New(nil, nil, genreSvc, m,
		func() error { return nil },
		func() error { return nil },
	)
	return h.Router()
}

func TestGenreHandler_CreateAndList(t *testing.T) {
	router := setupGenreRouter()

	// Create
	body := `{"name":"Action"}`
	req := httptest.NewRequest("POST", "/v1/genres", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Create: got status %d, want %d. Body: %s", rr.Code, http.StatusCreated, rr.Body.String())
	}

	var created domain.Genre
	json.NewDecoder(rr.Body).Decode(&created)
	if created.Name != "Action" {
		t.Errorf("got name %q, want %q", created.Name, "Action")
	}

	// List
	req = httptest.NewRequest("GET", "/v1/genres", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("List: got status %d, want %d", rr.Code, http.StatusOK)
	}

	var genres []domain.Genre
	json.NewDecoder(rr.Body).Decode(&genres)
	if len(genres) != 1 {
		t.Errorf("got %d genres, want 1", len(genres))
	}
}

func TestGenreHandler_Create_EmptyName(t *testing.T) {
	router := setupGenreRouter()

	req := httptest.NewRequest("POST", "/v1/genres", bytes.NewBufferString(`{"name":""}`))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestHealthHandler(t *testing.T) {
	router := setupGenreRouter()

	// Healthz
	req := httptest.NewRequest("GET", "/healthz", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("healthz: got status %d, want %d", rr.Code, http.StatusOK)
	}

	// Readyz
	req = httptest.NewRequest("GET", "/readyz", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("readyz: got status %d, want %d", rr.Code, http.StatusOK)
	}
}
