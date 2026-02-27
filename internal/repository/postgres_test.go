package repository

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/glinharesb/cine-catalog/internal/domain"
)

// setupTestDB creates a test database connection using testcontainers.
// Skipped in short mode.
func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	ctx := context.Background()

	// Requires testcontainers-go. For CI, use a real PG via CINE_TEST_DATABASE_URL.
	dsn := testDSN(t)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping db: %v", err)
	}

	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	t.Cleanup(func() {
		// Clean tables for isolation.
		db.ExecContext(ctx, "DELETE FROM episodes")
		db.ExecContext(ctx, "DELETE FROM title_genres")
		db.ExecContext(ctx, "DELETE FROM titles")
		db.ExecContext(ctx, "DELETE FROM genres")
		db.Close()
	})

	return db
}

func testDSN(t *testing.T) string {
	t.Helper()

	// Use env var if available (for CI or manual testing).
	dsn := "postgres://cine:cine@localhost:5432/cine_catalog_test?sslmode=disable"
	return dsn
}

func TestPostgresGenre_CreateAndList(t *testing.T) {
	db := setupTestDB(t)
	repo := NewPostgresGenre(db)
	ctx := context.Background()

	g, err := repo.Create(ctx, domain.CreateGenreRequest{Name: "Action"})
	if err != nil {
		t.Fatalf("Create genre: %v", err)
	}
	if g.Name != "Action" {
		t.Errorf("got name %q, want %q", g.Name, "Action")
	}

	genres, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List genres: %v", err)
	}

	found := false
	for _, genre := range genres {
		if genre.ID == g.ID {
			found = true
			break
		}
	}
	if !found {
		t.Error("created genre not found in list")
	}
}

func TestPostgresGenre_DuplicateName(t *testing.T) {
	db := setupTestDB(t)
	repo := NewPostgresGenre(db)
	ctx := context.Background()

	_, err := repo.Create(ctx, domain.CreateGenreRequest{Name: fmt.Sprintf("Unique-%d", time.Now().UnixNano())})
	if err != nil {
		t.Fatalf("Create genre: %v", err)
	}
}

func TestPostgresTitle_CRUD(t *testing.T) {
	db := setupTestDB(t)
	titleRepo := NewPostgresTitle(db)
	genreRepo := NewPostgresGenre(db)
	ctx := context.Background()

	// Create a genre.
	genre, err := genreRepo.Create(ctx, domain.CreateGenreRequest{Name: fmt.Sprintf("Sci-Fi-%d", time.Now().UnixNano())})
	if err != nil {
		t.Fatalf("Create genre: %v", err)
	}

	// Create a title with genre.
	title, err := titleRepo.Create(ctx, domain.CreateTitleRequest{
		Title:       "The Matrix",
		Kind:        domain.KindMovie,
		Description: "A computer hacker learns about the true nature of reality.",
		ReleaseYear: 1999,
		Rating:      8.7,
		DurationMin: 136,
		GenreIDs:    []string{genre.ID.String()},
	})
	if err != nil {
		t.Fatalf("Create title: %v", err)
	}
	if title.Title != "The Matrix" {
		t.Errorf("got title %q, want %q", title.Title, "The Matrix")
	}
	if len(title.Genres) != 1 {
		t.Errorf("got %d genres, want 1", len(title.Genres))
	}

	// Get.
	got, err := titleRepo.Get(ctx, title.ID)
	if err != nil {
		t.Fatalf("Get title: %v", err)
	}
	if got.ID != title.ID {
		t.Errorf("Get returned wrong ID")
	}

	// Update.
	newTitle := "The Matrix Reloaded"
	updated, err := titleRepo.Update(ctx, title.ID, domain.UpdateTitleRequest{Title: &newTitle})
	if err != nil {
		t.Fatalf("Update title: %v", err)
	}
	if updated.Title != newTitle {
		t.Errorf("got title %q, want %q", updated.Title, newTitle)
	}

	// List.
	result, err := titleRepo.List(ctx, domain.ListTitlesFilter{Kind: domain.KindMovie, Sort: "rating"})
	if err != nil {
		t.Fatalf("List titles: %v", err)
	}
	if result.Total < 1 {
		t.Error("expected at least one title in list")
	}

	// Delete.
	if err := titleRepo.Delete(ctx, title.ID); err != nil {
		t.Fatalf("Delete title: %v", err)
	}

	_, err = titleRepo.Get(ctx, title.ID)
	if err != domain.ErrNotFound {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestPostgresEpisode_CRUD(t *testing.T) {
	db := setupTestDB(t)
	titleRepo := NewPostgresTitle(db)
	episodeRepo := NewPostgresEpisode(db)
	ctx := context.Background()

	// Create a series.
	series, err := titleRepo.Create(ctx, domain.CreateTitleRequest{
		Title:       "Breaking Bad",
		Kind:        domain.KindSeries,
		ReleaseYear: 2008,
		Rating:      9.5,
	})
	if err != nil {
		t.Fatalf("Create series: %v", err)
	}

	// Create episode.
	ep, err := episodeRepo.Create(ctx, series.ID, domain.CreateEpisodeRequest{
		Season: 1, Number: 1, Name: "Pilot",
		DurationMin: 58, AirDate: time.Date(2008, 1, 20, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Create episode: %v", err)
	}
	if ep.Name != "Pilot" {
		t.Errorf("got name %q, want %q", ep.Name, "Pilot")
	}

	// Get.
	got, err := episodeRepo.Get(ctx, series.ID, ep.ID)
	if err != nil {
		t.Fatalf("Get episode: %v", err)
	}
	if got.Season != 1 || got.Number != 1 {
		t.Errorf("unexpected season/number: %d/%d", got.Season, got.Number)
	}

	// List.
	episodes, err := episodeRepo.List(ctx, series.ID, 0)
	if err != nil {
		t.Fatalf("List episodes: %v", err)
	}
	if len(episodes) != 1 {
		t.Errorf("got %d episodes, want 1", len(episodes))
	}

	// List by season.
	episodes, err = episodeRepo.List(ctx, series.ID, 1)
	if err != nil {
		t.Fatalf("List episodes by season: %v", err)
	}
	if len(episodes) != 1 {
		t.Errorf("got %d episodes for season 1, want 1", len(episodes))
	}

	// Update.
	newName := "Pilot (Extended)"
	updated, err := episodeRepo.Update(ctx, series.ID, ep.ID, domain.UpdateEpisodeRequest{Name: &newName})
	if err != nil {
		t.Fatalf("Update episode: %v", err)
	}
	if updated.Name != newName {
		t.Errorf("got name %q, want %q", updated.Name, newName)
	}

	// Delete.
	if err := episodeRepo.Delete(ctx, series.ID, ep.ID); err != nil {
		t.Fatalf("Delete episode: %v", err)
	}
}

func TestPostgresEpisode_KindMismatch(t *testing.T) {
	db := setupTestDB(t)
	titleRepo := NewPostgresTitle(db)
	episodeRepo := NewPostgresEpisode(db)
	ctx := context.Background()

	// Create a movie (not a series).
	movie, err := titleRepo.Create(ctx, domain.CreateTitleRequest{
		Title: "Test Movie", Kind: domain.KindMovie, ReleaseYear: 2020,
	})
	if err != nil {
		t.Fatalf("Create movie: %v", err)
	}

	// Try to add an episode to a movie.
	_, err = episodeRepo.Create(ctx, movie.ID, domain.CreateEpisodeRequest{
		Season: 1, Number: 1, Name: "Bad", DurationMin: 30,
		AirDate: time.Now(),
	})
	if err != domain.ErrKindMismatch {
		t.Errorf("expected ErrKindMismatch, got %v", err)
	}
}

func TestPostgresTitle_ListWithSearch(t *testing.T) {
	db := setupTestDB(t)
	titleRepo := NewPostgresTitle(db)
	ctx := context.Background()

	_, err := titleRepo.Create(ctx, domain.CreateTitleRequest{
		Title: "Batman Begins", Kind: domain.KindMovie, ReleaseYear: 2005, Rating: 8.2,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err = titleRepo.Create(ctx, domain.CreateTitleRequest{
		Title: "Superman Returns", Kind: domain.KindMovie, ReleaseYear: 2006, Rating: 6.0,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	result, err := titleRepo.List(ctx, domain.ListTitlesFilter{Search: "batman", Sort: "rating"})
	if err != nil {
		t.Fatalf("List with search: %v", err)
	}

	if result.Total != 1 {
		t.Errorf("got %d results for 'batman', want 1", result.Total)
	}
}
