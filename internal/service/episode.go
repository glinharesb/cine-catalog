package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/glinharesb/cine-catalog/internal/cache"
	"github.com/glinharesb/cine-catalog/internal/domain"
	"github.com/glinharesb/cine-catalog/internal/repository"
)

// EpisodeService handles business logic for episodes with cache-aside.
type EpisodeService struct {
	repo     repository.EpisodeRepository
	cache    cache.Cache
	cacheTTL time.Duration
}

func NewEpisodeService(repo repository.EpisodeRepository, c cache.Cache, ttl time.Duration) *EpisodeService {
	return &EpisodeService{repo: repo, cache: c, cacheTTL: ttl}
}

func (s *EpisodeService) Create(ctx context.Context, titleID uuid.UUID, req domain.CreateEpisodeRequest) (domain.Episode, error) {
	if err := req.Validate(); err != nil {
		return domain.Episode{}, err
	}

	episode, err := s.repo.Create(ctx, titleID, req)
	if err != nil {
		return domain.Episode{}, fmt.Errorf("create episode: %w", err)
	}

	s.invalidateEpisodeCache(ctx, titleID)
	return episode, nil
}

func (s *EpisodeService) Get(ctx context.Context, titleID, episodeID uuid.UUID) (domain.Episode, error) {
	return s.repo.Get(ctx, titleID, episodeID)
}

func (s *EpisodeService) List(ctx context.Context, titleID uuid.UUID, season int) ([]domain.Episode, error) {
	key := cache.EpisodesKey(titleID.String(), season)

	// Check cache.
	if data, err := s.cache.Get(ctx, key); err == nil {
		var episodes []domain.Episode
		if err := json.Unmarshal(data, &episodes); err == nil {
			return episodes, nil
		}
	}

	// Cache miss.
	episodes, err := s.repo.List(ctx, titleID, season)
	if err != nil {
		return nil, fmt.Errorf("list episodes: %w", err)
	}

	// Populate cache.
	if data, err := json.Marshal(episodes); err == nil {
		if err := s.cache.Set(ctx, key, data, s.cacheTTL); err != nil {
			slog.Warn("failed to cache episodes", "title_id", titleID, "error", err)
		}
	}

	return episodes, nil
}

func (s *EpisodeService) Update(ctx context.Context, titleID, episodeID uuid.UUID, req domain.UpdateEpisodeRequest) (domain.Episode, error) {
	if err := req.Validate(); err != nil {
		return domain.Episode{}, err
	}

	episode, err := s.repo.Update(ctx, titleID, episodeID, req)
	if err != nil {
		return domain.Episode{}, fmt.Errorf("update episode: %w", err)
	}

	s.invalidateEpisodeCache(ctx, titleID)
	return episode, nil
}

func (s *EpisodeService) Delete(ctx context.Context, titleID, episodeID uuid.UUID) error {
	if err := s.repo.Delete(ctx, titleID, episodeID); err != nil {
		return fmt.Errorf("delete episode: %w", err)
	}

	s.invalidateEpisodeCache(ctx, titleID)
	return nil
}

func (s *EpisodeService) invalidateEpisodeCache(ctx context.Context, titleID uuid.UUID) {
	if err := s.cache.DeleteByPrefix(ctx, "cine:episodes:"+titleID.String()); err != nil {
		slog.Warn("failed to invalidate episodes cache", "title_id", titleID, "error", err)
	}
}
