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

type mockGenreRepo struct {
	createFn func(ctx context.Context, req domain.CreateGenreRequest) (domain.Genre, error)
	listFn   func(ctx context.Context) ([]domain.Genre, error)
}

func (m *mockGenreRepo) Create(ctx context.Context, req domain.CreateGenreRequest) (domain.Genre, error) {
	return m.createFn(ctx, req)
}

func (m *mockGenreRepo) List(ctx context.Context) ([]domain.Genre, error) {
	return m.listFn(ctx)
}

func TestGenreService_Create(t *testing.T) {
	id := uuid.New()
	genre := domain.Genre{ID: id, Name: "Action"}

	repo := &mockGenreRepo{
		createFn: func(_ context.Context, _ domain.CreateGenreRequest) (domain.Genre, error) {
			return genre, nil
		},
	}
	svc := NewGenreService(repo, cache.NewMemoryCache(), time.Minute)

	got, err := svc.Create(context.Background(), domain.CreateGenreRequest{Name: "Action"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.Name != "Action" {
		t.Errorf("got name %q, want %q", got.Name, "Action")
	}
}

func TestGenreService_Create_ValidationError(t *testing.T) {
	svc := NewGenreService(nil, cache.NewMemoryCache(), time.Minute)

	_, err := svc.Create(context.Background(), domain.CreateGenreRequest{})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestGenreService_List_CacheHit(t *testing.T) {
	genres := []domain.Genre{
		{ID: uuid.New(), Name: "Action"},
		{ID: uuid.New(), Name: "Comedy"},
	}

	callCount := 0
	repo := &mockGenreRepo{
		listFn: func(_ context.Context) ([]domain.Genre, error) {
			callCount++
			return genres, nil
		},
	}
	svc := NewGenreService(repo, cache.NewMemoryCache(), time.Minute)

	ctx := context.Background()

	_, err := svc.List(ctx)
	if err != nil {
		t.Fatalf("List (miss): %v", err)
	}

	got, err := svc.List(ctx)
	if err != nil {
		t.Fatalf("List (hit): %v", err)
	}

	if len(got) != 2 {
		t.Errorf("got %d genres, want 2", len(got))
	}
	if callCount != 1 {
		t.Errorf("repo.List called %d times, want 1", callCount)
	}
}
