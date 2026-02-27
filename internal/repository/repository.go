package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/glinharesb/cine-catalog/internal/domain"
)

// TitleRepository defines persistence operations for titles.
type TitleRepository interface {
	Create(ctx context.Context, req domain.CreateTitleRequest) (domain.Title, error)
	Get(ctx context.Context, id uuid.UUID) (domain.Title, error)
	List(ctx context.Context, filter domain.ListTitlesFilter) (domain.ListResult[domain.Title], error)
	Update(ctx context.Context, id uuid.UUID, req domain.UpdateTitleRequest) (domain.Title, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// EpisodeRepository defines persistence operations for episodes.
type EpisodeRepository interface {
	Create(ctx context.Context, titleID uuid.UUID, req domain.CreateEpisodeRequest) (domain.Episode, error)
	Get(ctx context.Context, titleID, episodeID uuid.UUID) (domain.Episode, error)
	List(ctx context.Context, titleID uuid.UUID, season int) ([]domain.Episode, error)
	Update(ctx context.Context, titleID, episodeID uuid.UUID, req domain.UpdateEpisodeRequest) (domain.Episode, error)
	Delete(ctx context.Context, titleID, episodeID uuid.UUID) error
}

// GenreRepository defines persistence operations for genres.
type GenreRepository interface {
	Create(ctx context.Context, req domain.CreateGenreRequest) (domain.Genre, error)
	List(ctx context.Context) ([]domain.Genre, error)
}
