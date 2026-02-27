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

type mockEpisodeRepo struct {
	createFn func(ctx context.Context, titleID uuid.UUID, req domain.CreateEpisodeRequest) (domain.Episode, error)
	getFn    func(ctx context.Context, titleID, episodeID uuid.UUID) (domain.Episode, error)
	listFn   func(ctx context.Context, titleID uuid.UUID, season int) ([]domain.Episode, error)
	updateFn func(ctx context.Context, titleID, episodeID uuid.UUID, req domain.UpdateEpisodeRequest) (domain.Episode, error)
	deleteFn func(ctx context.Context, titleID, episodeID uuid.UUID) error
}

func (m *mockEpisodeRepo) Create(ctx context.Context, titleID uuid.UUID, req domain.CreateEpisodeRequest) (domain.Episode, error) {
	return m.createFn(ctx, titleID, req)
}

func (m *mockEpisodeRepo) Get(ctx context.Context, titleID, episodeID uuid.UUID) (domain.Episode, error) {
	return m.getFn(ctx, titleID, episodeID)
}

func (m *mockEpisodeRepo) List(ctx context.Context, titleID uuid.UUID, season int) ([]domain.Episode, error) {
	return m.listFn(ctx, titleID, season)
}

func (m *mockEpisodeRepo) Update(ctx context.Context, titleID, episodeID uuid.UUID, req domain.UpdateEpisodeRequest) (domain.Episode, error) {
	return m.updateFn(ctx, titleID, episodeID, req)
}

func (m *mockEpisodeRepo) Delete(ctx context.Context, titleID, episodeID uuid.UUID) error {
	return m.deleteFn(ctx, titleID, episodeID)
}

func TestEpisodeService_Create(t *testing.T) {
	titleID := uuid.New()
	epID := uuid.New()
	episode := domain.Episode{
		ID: epID, TitleID: titleID, Season: 1, Number: 1,
		Name: "Pilot", DurationMin: 45, AirDate: time.Now(),
	}

	repo := &mockEpisodeRepo{
		createFn: func(_ context.Context, _ uuid.UUID, _ domain.CreateEpisodeRequest) (domain.Episode, error) {
			return episode, nil
		},
	}
	svc := NewEpisodeService(repo, cache.NewMemoryCache(), time.Minute)

	got, err := svc.Create(context.Background(), titleID, domain.CreateEpisodeRequest{
		Season: 1, Number: 1, Name: "Pilot", DurationMin: 45, AirDate: time.Now(),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.ID != epID {
		t.Errorf("got ID %v, want %v", got.ID, epID)
	}
}

func TestEpisodeService_Create_ValidationError(t *testing.T) {
	svc := NewEpisodeService(nil, cache.NewMemoryCache(), time.Minute)

	_, err := svc.Create(context.Background(), uuid.New(), domain.CreateEpisodeRequest{})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestEpisodeService_List_CacheHit(t *testing.T) {
	titleID := uuid.New()
	episodes := []domain.Episode{
		{ID: uuid.New(), TitleID: titleID, Season: 1, Number: 1, Name: "Pilot"},
	}

	callCount := 0
	repo := &mockEpisodeRepo{
		listFn: func(_ context.Context, _ uuid.UUID, _ int) ([]domain.Episode, error) {
			callCount++
			return episodes, nil
		},
	}
	svc := NewEpisodeService(repo, cache.NewMemoryCache(), time.Minute)

	ctx := context.Background()

	_, err := svc.List(ctx, titleID, 0)
	if err != nil {
		t.Fatalf("List (miss): %v", err)
	}

	_, err = svc.List(ctx, titleID, 0)
	if err != nil {
		t.Fatalf("List (hit): %v", err)
	}

	if callCount != 1 {
		t.Errorf("repo.List called %d times, want 1", callCount)
	}
}
