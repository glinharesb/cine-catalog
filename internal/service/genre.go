package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/glinharesb/cine-catalog/internal/cache"
	"github.com/glinharesb/cine-catalog/internal/domain"
	"github.com/glinharesb/cine-catalog/internal/repository"
)

// GenreService handles business logic for genres with cache-aside.
type GenreService struct {
	repo     repository.GenreRepository
	cache    cache.Cache
	cacheTTL time.Duration
}

func NewGenreService(repo repository.GenreRepository, c cache.Cache, ttl time.Duration) *GenreService {
	return &GenreService{repo: repo, cache: c, cacheTTL: ttl}
}

func (s *GenreService) Create(ctx context.Context, req domain.CreateGenreRequest) (domain.Genre, error) {
	if err := req.Validate(); err != nil {
		return domain.Genre{}, err
	}

	genre, err := s.repo.Create(ctx, req)
	if err != nil {
		return domain.Genre{}, fmt.Errorf("create genre: %w", err)
	}

	// Invalidate genres list cache.
	if err := s.cache.Delete(ctx, cache.GenresKey()); err != nil {
		slog.Warn("failed to invalidate genres cache", "error", err)
	}

	return genre, nil
}

func (s *GenreService) List(ctx context.Context) ([]domain.Genre, error) {
	key := cache.GenresKey()

	// Check cache.
	if data, err := s.cache.Get(ctx, key); err == nil {
		var genres []domain.Genre
		if err := json.Unmarshal(data, &genres); err == nil {
			return genres, nil
		}
	}

	// Cache miss.
	genres, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list genres: %w", err)
	}

	// Populate cache.
	if data, err := json.Marshal(genres); err == nil {
		if err := s.cache.Set(ctx, key, data, s.cacheTTL); err != nil {
			slog.Warn("failed to cache genres", "error", err)
		}
	}

	return genres, nil
}
