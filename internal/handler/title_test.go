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

// mockTitleRepo for handler tests.
type mockTitleRepo struct {
	titles map[uuid.UUID]domain.Title
}

func newMockTitleRepo() *mockTitleRepo {
	return &mockTitleRepo{titles: make(map[uuid.UUID]domain.Title)}
}

func (m *mockTitleRepo) Create(_ context.Context, req domain.CreateTitleRequest) (domain.Title, error) {
	t := domain.Title{
		ID:          uuid.New(),
		Title:       req.Title,
		Kind:        req.Kind,
		Description: req.Description,
		ReleaseYear: req.ReleaseYear,
		Rating:      req.Rating,
		DurationMin: req.DurationMin,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	m.titles[t.ID] = t
	return t, nil
}

func (m *mockTitleRepo) Get(_ context.Context, id uuid.UUID) (domain.Title, error) {
	t, ok := m.titles[id]
	if !ok {
		return domain.Title{}, domain.ErrNotFound
	}
	return t, nil
}

func (m *mockTitleRepo) List(_ context.Context, _ domain.ListTitlesFilter) (domain.ListResult[domain.Title], error) {
	var items []domain.Title
	for _, t := range m.titles {
		items = append(items, t)
	}
	if items == nil {
		items = []domain.Title{}
	}
	return domain.ListResult[domain.Title]{
		Items: items, Total: len(items), Page: 1, PerPage: 20, TotalPages: 1,
	}, nil
}

func (m *mockTitleRepo) Update(_ context.Context, id uuid.UUID, req domain.UpdateTitleRequest) (domain.Title, error) {
	t, ok := m.titles[id]
	if !ok {
		return domain.Title{}, domain.ErrNotFound
	}
	if req.Title != nil {
		t.Title = *req.Title
	}
	t.UpdatedAt = time.Now()
	m.titles[id] = t
	return t, nil
}

func (m *mockTitleRepo) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := m.titles[id]; !ok {
		return domain.ErrNotFound
	}
	delete(m.titles, id)
	return nil
}

func setupTitleRouter() (http.Handler, *mockTitleRepo) {
	repo := newMockTitleRepo()
	c := cache.NewMemoryCache()
	titleSvc := service.NewTitleService(repo, c, time.Minute)
	m := metrics.New()

	h := New(titleSvc, nil, nil, m,
		func() error { return nil },
		func() error { return nil },
	)
	return h.Router(), repo
}

func TestTitleHandler_CreateAndGet(t *testing.T) {
	router, _ := setupTitleRouter()

	body := `{"title":"The Matrix","kind":"movie","release_year":1999,"rating":8.7,"duration_min":136}`
	req := httptest.NewRequest("POST", "/v1/titles", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Create: got status %d, want %d. Body: %s", rr.Code, http.StatusCreated, rr.Body.String())
	}

	var created domain.Title
	json.NewDecoder(rr.Body).Decode(&created)

	// GET the created title.
	req = httptest.NewRequest("GET", "/v1/titles/"+created.ID.String(), nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Get: got status %d, want %d", rr.Code, http.StatusOK)
	}

	var got domain.Title
	json.NewDecoder(rr.Body).Decode(&got)
	if got.Title != "The Matrix" {
		t.Errorf("got title %q, want %q", got.Title, "The Matrix")
	}
}

func TestTitleHandler_Create_InvalidBody(t *testing.T) {
	router, _ := setupTitleRouter()

	req := httptest.NewRequest("POST", "/v1/titles", bytes.NewBufferString(`{}`))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestTitleHandler_Get_NotFound(t *testing.T) {
	router, _ := setupTitleRouter()

	req := httptest.NewRequest("GET", "/v1/titles/"+uuid.New().String(), nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusNotFound)
	}
}

func TestTitleHandler_Get_InvalidID(t *testing.T) {
	router, _ := setupTitleRouter()

	req := httptest.NewRequest("GET", "/v1/titles/not-a-uuid", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestTitleHandler_List(t *testing.T) {
	router, _ := setupTitleRouter()

	req := httptest.NewRequest("GET", "/v1/titles", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rr.Code, http.StatusOK)
	}

	var result domain.ListResult[domain.Title]
	json.NewDecoder(rr.Body).Decode(&result)
	if result.Items == nil {
		t.Error("items should not be nil")
	}
}

func TestTitleHandler_Delete(t *testing.T) {
	router, repo := setupTitleRouter()

	// Create a title directly in repo.
	title, _ := repo.Create(context.Background(), domain.CreateTitleRequest{
		Title: "To Delete", Kind: domain.KindMovie, ReleaseYear: 2000,
	})

	req := httptest.NewRequest("DELETE", "/v1/titles/"+title.ID.String(), nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusNoContent)
	}
}
