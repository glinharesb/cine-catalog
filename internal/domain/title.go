package domain

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Sentinel errors for domain operations.
var (
	ErrNotFound       = errors.New("not found")
	ErrAlreadyExists  = errors.New("already exists")
	ErrInvalidInput   = errors.New("invalid input")
	ErrKindMismatch   = errors.New("kind mismatch")
	ErrSeasonRequired = errors.New("season number required")
)

// TitleKind represents the type of a title (movie or series).
type TitleKind string

const (
	KindMovie  TitleKind = "movie"
	KindSeries TitleKind = "series"
)

func (k TitleKind) Valid() bool {
	return k == KindMovie || k == KindSeries
}

// Genre represents a content genre.
type Genre struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// Title represents a movie or series.
type Title struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Kind        TitleKind `json:"kind"`
	Description string    `json:"description"`
	ReleaseYear int       `json:"release_year"`
	Rating      float64   `json:"rating"`
	DurationMin int       `json:"duration_min"`
	Genres      []Genre   `json:"genres,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Episode represents a single episode of a series.
type Episode struct {
	ID          uuid.UUID `json:"id"`
	TitleID     uuid.UUID `json:"title_id"`
	Season      int       `json:"season"`
	Number      int       `json:"number"`
	Name        string    `json:"name"`
	DurationMin int       `json:"duration_min"`
	AirDate     time.Time `json:"air_date"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateGenreRequest holds input for creating a genre.
type CreateGenreRequest struct {
	Name string `json:"name"`
}

func (r CreateGenreRequest) Validate() error {
	if r.Name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if len(r.Name) > 100 {
		return fmt.Errorf("%w: name must be 100 characters or less", ErrInvalidInput)
	}
	return nil
}

// CreateTitleRequest holds input for creating a title.
type CreateTitleRequest struct {
	Title       string    `json:"title"`
	Kind        TitleKind `json:"kind"`
	Description string    `json:"description"`
	ReleaseYear int       `json:"release_year"`
	Rating      float64   `json:"rating"`
	DurationMin int       `json:"duration_min"`
	GenreIDs    []string  `json:"genre_ids"`
}

func (r CreateTitleRequest) Validate() error {
	if r.Title == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if len(r.Title) > 500 {
		return fmt.Errorf("%w: title must be 500 characters or less", ErrInvalidInput)
	}
	if !r.Kind.Valid() {
		return fmt.Errorf("%w: kind must be 'movie' or 'series'", ErrInvalidInput)
	}
	if r.ReleaseYear < 1888 || r.ReleaseYear > 2100 {
		return fmt.Errorf("%w: release_year must be between 1888 and 2100", ErrInvalidInput)
	}
	if r.Rating < 0 || r.Rating > 10 {
		return fmt.Errorf("%w: rating must be between 0 and 10", ErrInvalidInput)
	}
	if r.DurationMin < 0 {
		return fmt.Errorf("%w: duration_min must be non-negative", ErrInvalidInput)
	}
	for _, id := range r.GenreIDs {
		if _, err := uuid.Parse(id); err != nil {
			return fmt.Errorf("%w: invalid genre_id %q", ErrInvalidInput, id)
		}
	}
	return nil
}

// UpdateTitleRequest holds input for updating a title.
type UpdateTitleRequest struct {
	Title       *string    `json:"title,omitempty"`
	Description *string    `json:"description,omitempty"`
	ReleaseYear *int       `json:"release_year,omitempty"`
	Rating      *float64   `json:"rating,omitempty"`
	DurationMin *int       `json:"duration_min,omitempty"`
	GenreIDs    *[]string  `json:"genre_ids,omitempty"`
}

func (r UpdateTitleRequest) Validate() error {
	if r.Title != nil && *r.Title == "" {
		return fmt.Errorf("%w: title cannot be empty", ErrInvalidInput)
	}
	if r.Title != nil && len(*r.Title) > 500 {
		return fmt.Errorf("%w: title must be 500 characters or less", ErrInvalidInput)
	}
	if r.ReleaseYear != nil && (*r.ReleaseYear < 1888 || *r.ReleaseYear > 2100) {
		return fmt.Errorf("%w: release_year must be between 1888 and 2100", ErrInvalidInput)
	}
	if r.Rating != nil && (*r.Rating < 0 || *r.Rating > 10) {
		return fmt.Errorf("%w: rating must be between 0 and 10", ErrInvalidInput)
	}
	if r.DurationMin != nil && *r.DurationMin < 0 {
		return fmt.Errorf("%w: duration_min must be non-negative", ErrInvalidInput)
	}
	if r.GenreIDs != nil {
		for _, id := range *r.GenreIDs {
			if _, err := uuid.Parse(id); err != nil {
				return fmt.Errorf("%w: invalid genre_id %q", ErrInvalidInput, id)
			}
		}
	}
	return nil
}

// CreateEpisodeRequest holds input for creating an episode.
type CreateEpisodeRequest struct {
	Season      int       `json:"season"`
	Number      int       `json:"number"`
	Name        string    `json:"name"`
	DurationMin int       `json:"duration_min"`
	AirDate     time.Time `json:"air_date"`
}

func (r CreateEpisodeRequest) Validate() error {
	if r.Season < 1 {
		return fmt.Errorf("%w: season must be >= 1", ErrInvalidInput)
	}
	if r.Number < 1 {
		return fmt.Errorf("%w: number must be >= 1", ErrInvalidInput)
	}
	if r.Name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if len(r.Name) > 500 {
		return fmt.Errorf("%w: name must be 500 characters or less", ErrInvalidInput)
	}
	if r.DurationMin < 0 {
		return fmt.Errorf("%w: duration_min must be non-negative", ErrInvalidInput)
	}
	return nil
}

// UpdateEpisodeRequest holds input for updating an episode.
type UpdateEpisodeRequest struct {
	Season      *int       `json:"season,omitempty"`
	Number      *int       `json:"number,omitempty"`
	Name        *string    `json:"name,omitempty"`
	DurationMin *int       `json:"duration_min,omitempty"`
	AirDate     *time.Time `json:"air_date,omitempty"`
}

func (r UpdateEpisodeRequest) Validate() error {
	if r.Season != nil && *r.Season < 1 {
		return fmt.Errorf("%w: season must be >= 1", ErrInvalidInput)
	}
	if r.Number != nil && *r.Number < 1 {
		return fmt.Errorf("%w: number must be >= 1", ErrInvalidInput)
	}
	if r.Name != nil && *r.Name == "" {
		return fmt.Errorf("%w: name cannot be empty", ErrInvalidInput)
	}
	if r.Name != nil && len(*r.Name) > 500 {
		return fmt.Errorf("%w: name must be 500 characters or less", ErrInvalidInput)
	}
	if r.DurationMin != nil && *r.DurationMin < 0 {
		return fmt.Errorf("%w: duration_min must be non-negative", ErrInvalidInput)
	}
	return nil
}

// ListTitlesFilter holds filter/pagination params for listing titles.
type ListTitlesFilter struct {
	Kind    TitleKind
	Genre   string
	YearMin int
	YearMax int
	Search  string
	Page    int
	PerPage int
	Sort    string
}

func (f *ListTitlesFilter) Normalize() {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PerPage < 1 || f.PerPage > 100 {
		f.PerPage = 20
	}
	if f.Sort == "" {
		f.Sort = "created_at"
	}
}

func (f ListTitlesFilter) ValidSort() bool {
	switch f.Sort {
	case "created_at", "title", "release_year", "rating":
		return true
	}
	return false
}

// ListResult wraps a paginated result set.
type ListResult[T any] struct {
	Items      []T `json:"items"`
	Total      int `json:"total"`
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	TotalPages int `json:"total_pages"`
}
