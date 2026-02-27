package repository

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/glinharesb/cine-catalog/internal/domain"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Migrate runs all SQL migration files in order.
func Migrate(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	// Enable trigram extension for text search.
	_, _ = db.ExecContext(ctx, "CREATE EXTENSION IF NOT EXISTS pg_trgm")

	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for i, entry := range entries {
		version := i + 1

		var applied int
		err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version = $1", version).Scan(&applied)
		if err != nil {
			return fmt.Errorf("check migration %d: %w", version, err)
		}
		if applied > 0 {
			continue
		}

		content, err := migrationsFS.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin tx for migration %d: %w", version, err)
		}

		if _, err := tx.ExecContext(ctx, string(content)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("exec migration %s: %w", entry.Name(), err)
		}

		if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", version); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %d: %w", version, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", version, err)
		}

		slog.Info("applied migration", "file", entry.Name(), "version", version)
	}

	return nil
}

// PostgresTitle implements TitleRepository using PostgreSQL.
type PostgresTitle struct {
	db *sql.DB
}

func NewPostgresTitle(db *sql.DB) *PostgresTitle {
	return &PostgresTitle{db: db}
}

func (r *PostgresTitle) Create(ctx context.Context, req domain.CreateTitleRequest) (domain.Title, error) {
	id := uuid.New()
	now := time.Now().UTC()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Title{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO titles (id, title, kind, description, release_year, rating, duration_min, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
	`, id, req.Title, req.Kind, req.Description, req.ReleaseYear, req.Rating, req.DurationMin, now)
	if err != nil {
		return domain.Title{}, fmt.Errorf("insert title: %w", err)
	}

	for _, gid := range req.GenreIDs {
		genreID, _ := uuid.Parse(gid)
		_, err = tx.ExecContext(ctx, `
			INSERT INTO title_genres (title_id, genre_id) VALUES ($1, $2)
		`, id, genreID)
		if err != nil {
			return domain.Title{}, fmt.Errorf("insert title_genre: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return domain.Title{}, fmt.Errorf("commit: %w", err)
	}

	return r.Get(ctx, id)
}

func (r *PostgresTitle) Get(ctx context.Context, id uuid.UUID) (domain.Title, error) {
	var t domain.Title
	err := r.db.QueryRowContext(ctx, `
		SELECT id, title, kind, description, release_year, rating, duration_min, created_at, updated_at
		FROM titles WHERE id = $1
	`, id).Scan(&t.ID, &t.Title, &t.Kind, &t.Description, &t.ReleaseYear, &t.Rating, &t.DurationMin, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return domain.Title{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Title{}, fmt.Errorf("query title: %w", err)
	}

	genres, err := r.getGenresForTitle(ctx, id)
	if err != nil {
		return domain.Title{}, err
	}
	t.Genres = genres

	return t, nil
}

func (r *PostgresTitle) getGenresForTitle(ctx context.Context, titleID uuid.UUID) ([]domain.Genre, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT g.id, g.name, g.created_at
		FROM genres g
		JOIN title_genres tg ON g.id = tg.genre_id
		WHERE tg.title_id = $1
		ORDER BY g.name
	`, titleID)
	if err != nil {
		return nil, fmt.Errorf("query genres for title: %w", err)
	}
	defer rows.Close()

	var genres []domain.Genre
	for rows.Next() {
		var g domain.Genre
		if err := rows.Scan(&g.ID, &g.Name, &g.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan genre: %w", err)
		}
		genres = append(genres, g)
	}
	return genres, rows.Err()
}

func (r *PostgresTitle) List(ctx context.Context, filter domain.ListTitlesFilter) (domain.ListResult[domain.Title], error) {
	filter.Normalize()

	var conditions []string
	var args []any
	argIdx := 1

	if filter.Kind != "" {
		conditions = append(conditions, fmt.Sprintf("t.kind = $%d", argIdx))
		args = append(args, filter.Kind)
		argIdx++
	}
	if filter.Genre != "" {
		conditions = append(conditions, fmt.Sprintf(`
			EXISTS (
				SELECT 1 FROM title_genres tg
				JOIN genres g ON g.id = tg.genre_id
				WHERE tg.title_id = t.id AND LOWER(g.name) = LOWER($%d)
			)`, argIdx))
		args = append(args, filter.Genre)
		argIdx++
	}
	if filter.YearMin > 0 {
		conditions = append(conditions, fmt.Sprintf("t.release_year >= $%d", argIdx))
		args = append(args, filter.YearMin)
		argIdx++
	}
	if filter.YearMax > 0 {
		conditions = append(conditions, fmt.Sprintf("t.release_year <= $%d", argIdx))
		args = append(args, filter.YearMax)
		argIdx++
	}
	if filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("t.title ILIKE $%d", argIdx))
		args = append(args, "%"+filter.Search+"%")
		argIdx++
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total.
	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM titles t %s", where)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return domain.ListResult[domain.Title]{}, fmt.Errorf("count titles: %w", err)
	}

	// Sort mapping.
	orderCol := "t.created_at"
	switch filter.Sort {
	case "title":
		orderCol = "t.title"
	case "release_year":
		orderCol = "t.release_year DESC"
	case "rating":
		orderCol = "t.rating DESC"
	}

	offset := (filter.Page - 1) * filter.PerPage
	query := fmt.Sprintf(`
		SELECT t.id, t.title, t.kind, t.description, t.release_year, t.rating, t.duration_min, t.created_at, t.updated_at
		FROM titles t %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, where, orderCol, argIdx, argIdx+1)
	args = append(args, filter.PerPage, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return domain.ListResult[domain.Title]{}, fmt.Errorf("query titles: %w", err)
	}
	defer rows.Close()

	var titles []domain.Title
	for rows.Next() {
		var t domain.Title
		if err := rows.Scan(&t.ID, &t.Title, &t.Kind, &t.Description, &t.ReleaseYear, &t.Rating, &t.DurationMin, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return domain.ListResult[domain.Title]{}, fmt.Errorf("scan title: %w", err)
		}
		genres, err := r.getGenresForTitle(ctx, t.ID)
		if err != nil {
			return domain.ListResult[domain.Title]{}, err
		}
		t.Genres = genres
		titles = append(titles, t)
	}
	if err := rows.Err(); err != nil {
		return domain.ListResult[domain.Title]{}, fmt.Errorf("iterate titles: %w", err)
	}

	if titles == nil {
		titles = []domain.Title{}
	}

	totalPages := int(math.Ceil(float64(total) / float64(filter.PerPage)))

	return domain.ListResult[domain.Title]{
		Items:      titles,
		Total:      total,
		Page:       filter.Page,
		PerPage:    filter.PerPage,
		TotalPages: totalPages,
	}, nil
}

func (r *PostgresTitle) Update(ctx context.Context, id uuid.UUID, req domain.UpdateTitleRequest) (domain.Title, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Title{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Check title exists.
	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM titles WHERE id = $1)", id).Scan(&exists); err != nil {
		return domain.Title{}, fmt.Errorf("check title exists: %w", err)
	}
	if !exists {
		return domain.Title{}, domain.ErrNotFound
	}

	var sets []string
	var args []any
	argIdx := 1

	if req.Title != nil {
		sets = append(sets, fmt.Sprintf("title = $%d", argIdx))
		args = append(args, *req.Title)
		argIdx++
	}
	if req.Description != nil {
		sets = append(sets, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *req.Description)
		argIdx++
	}
	if req.ReleaseYear != nil {
		sets = append(sets, fmt.Sprintf("release_year = $%d", argIdx))
		args = append(args, *req.ReleaseYear)
		argIdx++
	}
	if req.Rating != nil {
		sets = append(sets, fmt.Sprintf("rating = $%d", argIdx))
		args = append(args, *req.Rating)
		argIdx++
	}
	if req.DurationMin != nil {
		sets = append(sets, fmt.Sprintf("duration_min = $%d", argIdx))
		args = append(args, *req.DurationMin)
		argIdx++
	}

	if len(sets) > 0 {
		sets = append(sets, "updated_at = NOW()")
		query := fmt.Sprintf("UPDATE titles SET %s WHERE id = $%d", strings.Join(sets, ", "), argIdx)
		args = append(args, id)
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return domain.Title{}, fmt.Errorf("update title: %w", err)
		}
	}

	if req.GenreIDs != nil {
		if _, err := tx.ExecContext(ctx, "DELETE FROM title_genres WHERE title_id = $1", id); err != nil {
			return domain.Title{}, fmt.Errorf("delete title_genres: %w", err)
		}
		for _, gid := range *req.GenreIDs {
			genreID, _ := uuid.Parse(gid)
			if _, err := tx.ExecContext(ctx, "INSERT INTO title_genres (title_id, genre_id) VALUES ($1, $2)", id, genreID); err != nil {
				return domain.Title{}, fmt.Errorf("insert title_genre: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return domain.Title{}, fmt.Errorf("commit: %w", err)
	}

	return r.Get(ctx, id)
}

func (r *PostgresTitle) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM titles WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete title: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// PostgresEpisode implements EpisodeRepository using PostgreSQL.
type PostgresEpisode struct {
	db *sql.DB
}

func NewPostgresEpisode(db *sql.DB) *PostgresEpisode {
	return &PostgresEpisode{db: db}
}

func (r *PostgresEpisode) Create(ctx context.Context, titleID uuid.UUID, req domain.CreateEpisodeRequest) (domain.Episode, error) {
	// Verify the title exists and is a series.
	var kind domain.TitleKind
	err := r.db.QueryRowContext(ctx, "SELECT kind FROM titles WHERE id = $1", titleID).Scan(&kind)
	if err == sql.ErrNoRows {
		return domain.Episode{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Episode{}, fmt.Errorf("check title: %w", err)
	}
	if kind != domain.KindSeries {
		return domain.Episode{}, domain.ErrKindMismatch
	}

	id := uuid.New()
	now := time.Now().UTC()

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO episodes (id, title_id, season, number, name, duration_min, air_date, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, id, titleID, req.Season, req.Number, req.Name, req.DurationMin, req.AirDate, now)
	if err != nil {
		if strings.Contains(err.Error(), "unique constraint") || strings.Contains(err.Error(), "duplicate key") {
			return domain.Episode{}, domain.ErrAlreadyExists
		}
		return domain.Episode{}, fmt.Errorf("insert episode: %w", err)
	}

	return domain.Episode{
		ID:          id,
		TitleID:     titleID,
		Season:      req.Season,
		Number:      req.Number,
		Name:        req.Name,
		DurationMin: req.DurationMin,
		AirDate:     req.AirDate,
		CreatedAt:   now,
	}, nil
}

func (r *PostgresEpisode) Get(ctx context.Context, titleID, episodeID uuid.UUID) (domain.Episode, error) {
	var e domain.Episode
	err := r.db.QueryRowContext(ctx, `
		SELECT id, title_id, season, number, name, duration_min, air_date, created_at
		FROM episodes WHERE id = $1 AND title_id = $2
	`, episodeID, titleID).Scan(&e.ID, &e.TitleID, &e.Season, &e.Number, &e.Name, &e.DurationMin, &e.AirDate, &e.CreatedAt)
	if err == sql.ErrNoRows {
		return domain.Episode{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Episode{}, fmt.Errorf("query episode: %w", err)
	}
	return e, nil
}

func (r *PostgresEpisode) List(ctx context.Context, titleID uuid.UUID, season int) ([]domain.Episode, error) {
	var query string
	var args []any

	if season > 0 {
		query = `
			SELECT id, title_id, season, number, name, duration_min, air_date, created_at
			FROM episodes WHERE title_id = $1 AND season = $2
			ORDER BY season, number
		`
		args = []any{titleID, season}
	} else {
		query = `
			SELECT id, title_id, season, number, name, duration_min, air_date, created_at
			FROM episodes WHERE title_id = $1
			ORDER BY season, number
		`
		args = []any{titleID}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query episodes: %w", err)
	}
	defer rows.Close()

	var episodes []domain.Episode
	for rows.Next() {
		var e domain.Episode
		if err := rows.Scan(&e.ID, &e.TitleID, &e.Season, &e.Number, &e.Name, &e.DurationMin, &e.AirDate, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan episode: %w", err)
		}
		episodes = append(episodes, e)
	}
	if episodes == nil {
		episodes = []domain.Episode{}
	}
	return episodes, rows.Err()
}

func (r *PostgresEpisode) Update(ctx context.Context, titleID, episodeID uuid.UUID, req domain.UpdateEpisodeRequest) (domain.Episode, error) {
	var exists bool
	if err := r.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM episodes WHERE id = $1 AND title_id = $2)", episodeID, titleID).Scan(&exists); err != nil {
		return domain.Episode{}, fmt.Errorf("check episode exists: %w", err)
	}
	if !exists {
		return domain.Episode{}, domain.ErrNotFound
	}

	var sets []string
	var args []any
	argIdx := 1

	if req.Season != nil {
		sets = append(sets, fmt.Sprintf("season = $%d", argIdx))
		args = append(args, *req.Season)
		argIdx++
	}
	if req.Number != nil {
		sets = append(sets, fmt.Sprintf("number = $%d", argIdx))
		args = append(args, *req.Number)
		argIdx++
	}
	if req.Name != nil {
		sets = append(sets, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *req.Name)
		argIdx++
	}
	if req.DurationMin != nil {
		sets = append(sets, fmt.Sprintf("duration_min = $%d", argIdx))
		args = append(args, *req.DurationMin)
		argIdx++
	}
	if req.AirDate != nil {
		sets = append(sets, fmt.Sprintf("air_date = $%d", argIdx))
		args = append(args, *req.AirDate)
		argIdx++
	}

	if len(sets) > 0 {
		query := fmt.Sprintf("UPDATE episodes SET %s WHERE id = $%d AND title_id = $%d", strings.Join(sets, ", "), argIdx, argIdx+1)
		args = append(args, episodeID, titleID)
		if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
			return domain.Episode{}, fmt.Errorf("update episode: %w", err)
		}
	}

	return r.Get(ctx, titleID, episodeID)
}

func (r *PostgresEpisode) Delete(ctx context.Context, titleID, episodeID uuid.UUID) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM episodes WHERE id = $1 AND title_id = $2", episodeID, titleID)
	if err != nil {
		return fmt.Errorf("delete episode: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// PostgresGenre implements GenreRepository using PostgreSQL.
type PostgresGenre struct {
	db *sql.DB
}

func NewPostgresGenre(db *sql.DB) *PostgresGenre {
	return &PostgresGenre{db: db}
}

func (r *PostgresGenre) Create(ctx context.Context, req domain.CreateGenreRequest) (domain.Genre, error) {
	id := uuid.New()
	now := time.Now().UTC()

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO genres (id, name, created_at) VALUES ($1, $2, $3)
	`, id, req.Name, now)
	if err != nil {
		if strings.Contains(err.Error(), "unique constraint") || strings.Contains(err.Error(), "duplicate key") {
			return domain.Genre{}, domain.ErrAlreadyExists
		}
		return domain.Genre{}, fmt.Errorf("insert genre: %w", err)
	}

	return domain.Genre{ID: id, Name: req.Name, CreatedAt: now}, nil
}

func (r *PostgresGenre) List(ctx context.Context) ([]domain.Genre, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, name, created_at FROM genres ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("query genres: %w", err)
	}
	defer rows.Close()

	var genres []domain.Genre
	for rows.Next() {
		var g domain.Genre
		if err := rows.Scan(&g.ID, &g.Name, &g.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan genre: %w", err)
		}
		genres = append(genres, g)
	}
	if genres == nil {
		genres = []domain.Genre{}
	}
	return genres, rows.Err()
}
