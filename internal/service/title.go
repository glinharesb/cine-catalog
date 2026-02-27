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

// TitleService handles business logic for titles with cache-aside.
type TitleService struct {
	repo     repository.TitleRepository
	cache    cache.Cache
	cacheTTL time.Duration
}

func NewTitleService(repo repository.TitleRepository, c cache.Cache, ttl time.Duration) *TitleService {
	return &TitleService{repo: repo, cache: c, cacheTTL: ttl}
}

func (s *TitleService) Create(ctx context.Context, req domain.CreateTitleRequest) (domain.Title, error) {
	if err := req.Validate(); err != nil {
		return domain.Title{}, err
	}

	title, err := s.repo.Create(ctx, req)
	if err != nil {
		return domain.Title{}, fmt.Errorf("create title: %w", err)
	}

	// Invalidate list caches.
	if err := s.cache.DeleteByPrefix(ctx, "cine:titles:list:"); err != nil {
		slog.Warn("failed to invalidate title list cache", "error", err)
	}

	return title, nil
}

func (s *TitleService) Get(ctx context.Context, id uuid.UUID) (domain.Title, error) {
	key := cache.TitleKey(id.String())

	// Check cache.
	if data, err := s.cache.Get(ctx, key); err == nil {
		var title domain.Title
		if err := json.Unmarshal(data, &title); err == nil {
			return title, nil
		}
	}

	// Cache miss — query DB.
	title, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.Title{}, err
	}

	// Populate cache.
	if data, err := json.Marshal(title); err == nil {
		if err := s.cache.Set(ctx, key, data, s.cacheTTL); err != nil {
			slog.Warn("failed to cache title", "id", id, "error", err)
		}
	}

	return title, nil
}

func (s *TitleService) List(ctx context.Context, filter domain.ListTitlesFilter) (domain.ListResult[domain.Title], error) {
	filter.Normalize()
	if !filter.ValidSort() {
		return domain.ListResult[domain.Title]{}, fmt.Errorf("%w: invalid sort field %q", domain.ErrInvalidInput, filter.Sort)
	}

	filterStr := fmt.Sprintf("%s:%s:%d:%d:%s:%d:%d:%s",
		filter.Kind, filter.Genre, filter.YearMin, filter.YearMax,
		filter.Search, filter.Page, filter.PerPage, filter.Sort)
	key := cache.TitleListKey(cache.HashFilter(filterStr))

	// Check cache.
	if data, err := s.cache.Get(ctx, key); err == nil {
		var result domain.ListResult[domain.Title]
		if err := json.Unmarshal(data, &result); err == nil {
			return result, nil
		}
	}

	// Cache miss — query DB.
	result, err := s.repo.List(ctx, filter)
	if err != nil {
		return domain.ListResult[domain.Title]{}, fmt.Errorf("list titles: %w", err)
	}

	// Populate cache.
	if data, err := json.Marshal(result); err == nil {
		if err := s.cache.Set(ctx, key, data, s.cacheTTL); err != nil {
			slog.Warn("failed to cache title list", "error", err)
		}
	}

	return result, nil
}

func (s *TitleService) Update(ctx context.Context, id uuid.UUID, req domain.UpdateTitleRequest) (domain.Title, error) {
	if err := req.Validate(); err != nil {
		return domain.Title{}, err
	}

	title, err := s.repo.Update(ctx, id, req)
	if err != nil {
		return domain.Title{}, fmt.Errorf("update title: %w", err)
	}

	// Invalidate caches.
	if err := s.cache.Delete(ctx, cache.TitleKey(id.String())); err != nil {
		slog.Warn("failed to invalidate title cache", "id", id, "error", err)
	}
	if err := s.cache.DeleteByPrefix(ctx, "cine:titles:list:"); err != nil {
		slog.Warn("failed to invalidate title list cache", "error", err)
	}

	return title, nil
}

func (s *TitleService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete title: %w", err)
	}

	// Invalidate caches.
	if err := s.cache.Delete(ctx, cache.TitleKey(id.String())); err != nil {
		slog.Warn("failed to invalidate title cache", "id", id, "error", err)
	}
	if err := s.cache.DeleteByPrefix(ctx, "cine:titles:list:"); err != nil {
		slog.Warn("failed to invalidate title list cache", "error", err)
	}
	if err := s.cache.DeleteByPrefix(ctx, "cine:episodes:"+id.String()); err != nil {
		slog.Warn("failed to invalidate episodes cache", "id", id, "error", err)
	}

	return nil
}
