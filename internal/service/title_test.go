package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/glinharesb/cine-catalog/internal/cache"
	"github.com/glinharesb/cine-catalog/internal/domain"
)

// mockTitleRepo is a test double for repository.TitleRepository.
type mockTitleRepo struct {
	createFn func(ctx context.Context, req domain.CreateTitleRequest) (domain.Title, error)
	getFn    func(ctx context.Context, id uuid.UUID) (domain.Title, error)
	listFn   func(ctx context.Context, filter domain.ListTitlesFilter) (domain.ListResult[domain.Title], error)
	updateFn func(ctx context.Context, id uuid.UUID, req domain.UpdateTitleRequest) (domain.Title, error)
	deleteFn func(ctx context.Context, id uuid.UUID) error
}

func (m *mockTitleRepo) Create(ctx context.Context, req domain.CreateTitleRequest) (domain.Title, error) {
	return m.createFn(ctx, req)
}

func (m *mockTitleRepo) Get(ctx context.Context, id uuid.UUID) (domain.Title, error) {
	return m.getFn(ctx, id)
}

func (m *mockTitleRepo) List(ctx context.Context, filter domain.ListTitlesFilter) (domain.ListResult[domain.Title], error) {
	return m.listFn(ctx, filter)
}

func (m *mockTitleRepo) Update(ctx context.Context, id uuid.UUID, req domain.UpdateTitleRequest) (domain.Title, error) {
	return m.updateFn(ctx, id, req)
}

func (m *mockTitleRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}

func TestTitleService_Create(t *testing.T) {
	id := uuid.New()
	title := domain.Title{ID: id, Title: "The Matrix", Kind: domain.KindMovie, ReleaseYear: 1999}

	repo := &mockTitleRepo{
		createFn: func(_ context.Context, _ domain.CreateTitleRequest) (domain.Title, error) {
			return title, nil
		},
	}
	c := cache.NewMemoryCache()
	svc := NewTitleService(repo, c, time.Minute)

	req := domain.CreateTitleRequest{
		Title: "The Matrix", Kind: domain.KindMovie,
		ReleaseYear: 1999, Rating: 8.7,
	}

	got, err := svc.Create(context.Background(), req)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.ID != id {
		t.Errorf("got ID %v, want %v", got.ID, id)
	}
}

func TestTitleService_Create_ValidationError(t *testing.T) {
	svc := NewTitleService(nil, cache.NewMemoryCache(), time.Minute)

	_, err := svc.Create(context.Background(), domain.CreateTitleRequest{})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestTitleService_Get_CacheHit(t *testing.T) {
	id := uuid.New()
	title := domain.Title{ID: id, Title: "Cached Title", Kind: domain.KindMovie, ReleaseYear: 2020}

	callCount := 0
	repo := &mockTitleRepo{
		getFn: func(_ context.Context, _ uuid.UUID) (domain.Title, error) {
			callCount++
			return title, nil
		},
	}
	c := cache.NewMemoryCache()
	svc := NewTitleService(repo, c, time.Minute)

	ctx := context.Background()

	// First call — cache miss, hits repo.
	got1, err := svc.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get (miss): %v", err)
	}
	if got1.Title != "Cached Title" {
		t.Errorf("unexpected title: %s", got1.Title)
	}

	// Second call — cache hit, should NOT call repo again.
	got2, err := svc.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get (hit): %v", err)
	}
	if got2.Title != "Cached Title" {
		t.Errorf("unexpected title from cache: %s", got2.Title)
	}

	if callCount != 1 {
		t.Errorf("repo.Get called %d times, want 1", callCount)
	}
}

func TestTitleService_Get_NotFound(t *testing.T) {
	repo := &mockTitleRepo{
		getFn: func(_ context.Context, _ uuid.UUID) (domain.Title, error) {
			return domain.Title{}, domain.ErrNotFound
		},
	}
	svc := NewTitleService(repo, cache.NewMemoryCache(), time.Minute)

	_, err := svc.Get(context.Background(), uuid.New())
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestTitleService_Delete_InvalidatesCache(t *testing.T) {
	id := uuid.New()

	repo := &mockTitleRepo{
		getFn: func(_ context.Context, _ uuid.UUID) (domain.Title, error) {
			return domain.Title{ID: id, Title: "To Delete"}, nil
		},
		deleteFn: func(_ context.Context, _ uuid.UUID) error {
			return nil
		},
	}
	c := cache.NewMemoryCache()
	svc := NewTitleService(repo, c, time.Minute)

	ctx := context.Background()

	// Populate cache.
	_, _ = svc.Get(ctx, id)

	// Delete should invalidate.
	if err := svc.Delete(ctx, id); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	// Cache should be empty for this key.
	_, err := c.Get(ctx, cache.TitleKey(id.String()))
	if err != cache.ErrCacheMiss {
		t.Errorf("expected cache miss after delete, got %v", err)
	}
}

func TestTitleService_List(t *testing.T) {
	result := domain.ListResult[domain.Title]{
		Items:      []domain.Title{{ID: uuid.New(), Title: "Test"}},
		Total:      1,
		Page:       1,
		PerPage:    20,
		TotalPages: 1,
	}

	repo := &mockTitleRepo{
		listFn: func(_ context.Context, _ domain.ListTitlesFilter) (domain.ListResult[domain.Title], error) {
			return result, nil
		},
	}
	svc := NewTitleService(repo, cache.NewMemoryCache(), time.Minute)

	got, err := svc.List(context.Background(), domain.ListTitlesFilter{Sort: "rating"})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if got.Total != 1 {
		t.Errorf("got total %d, want 1", got.Total)
	}
}

func TestTitleService_List_InvalidSort(t *testing.T) {
	svc := NewTitleService(nil, cache.NewMemoryCache(), time.Minute)

	_, err := svc.List(context.Background(), domain.ListTitlesFilter{Sort: "invalid"})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput for invalid sort, got %v", err)
	}
}
