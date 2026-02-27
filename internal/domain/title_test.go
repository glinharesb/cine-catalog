package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCreateGenreRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     CreateGenreRequest
		wantErr bool
	}{
		{name: "valid", req: CreateGenreRequest{Name: "Action"}, wantErr: false},
		{name: "empty name", req: CreateGenreRequest{Name: ""}, wantErr: true},
		{name: "name too long", req: CreateGenreRequest{Name: string(make([]byte, 101))}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, ErrInvalidInput) {
				t.Errorf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestCreateTitleRequest_Validate(t *testing.T) {
	validID := uuid.New().String()

	tests := []struct {
		name    string
		req     CreateTitleRequest
		wantErr bool
	}{
		{
			name: "valid movie",
			req: CreateTitleRequest{
				Title: "The Matrix", Kind: KindMovie,
				ReleaseYear: 1999, Rating: 8.7, DurationMin: 136,
			},
			wantErr: false,
		},
		{
			name: "valid series with genres",
			req: CreateTitleRequest{
				Title: "Breaking Bad", Kind: KindSeries,
				ReleaseYear: 2008, Rating: 9.5, DurationMin: 0,
				GenreIDs: []string{validID},
			},
			wantErr: false,
		},
		{
			name:    "empty title",
			req:     CreateTitleRequest{Kind: KindMovie, ReleaseYear: 2000},
			wantErr: true,
		},
		{
			name: "invalid kind",
			req: CreateTitleRequest{
				Title: "Test", Kind: "documentary",
				ReleaseYear: 2000,
			},
			wantErr: true,
		},
		{
			name: "year too low",
			req: CreateTitleRequest{
				Title: "Test", Kind: KindMovie, ReleaseYear: 1800,
			},
			wantErr: true,
		},
		{
			name: "rating out of range",
			req: CreateTitleRequest{
				Title: "Test", Kind: KindMovie,
				ReleaseYear: 2000, Rating: 11,
			},
			wantErr: true,
		},
		{
			name: "negative duration",
			req: CreateTitleRequest{
				Title: "Test", Kind: KindMovie,
				ReleaseYear: 2000, DurationMin: -1,
			},
			wantErr: true,
		},
		{
			name: "invalid genre id",
			req: CreateTitleRequest{
				Title: "Test", Kind: KindMovie,
				ReleaseYear: 2000, GenreIDs: []string{"not-a-uuid"},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, ErrInvalidInput) {
				t.Errorf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestCreateEpisodeRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     CreateEpisodeRequest
		wantErr bool
	}{
		{
			name: "valid",
			req: CreateEpisodeRequest{
				Season: 1, Number: 1, Name: "Pilot",
				DurationMin: 45, AirDate: time.Now(),
			},
			wantErr: false,
		},
		{name: "zero season", req: CreateEpisodeRequest{Season: 0, Number: 1, Name: "Pilot"}, wantErr: true},
		{name: "zero number", req: CreateEpisodeRequest{Season: 1, Number: 0, Name: "Pilot"}, wantErr: true},
		{name: "empty name", req: CreateEpisodeRequest{Season: 1, Number: 1, Name: ""}, wantErr: true},
		{name: "negative duration", req: CreateEpisodeRequest{Season: 1, Number: 1, Name: "Pilot", DurationMin: -5}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestUpdateTitleRequest_Validate(t *testing.T) {
	empty := ""
	validRating := 8.5
	badRating := -1.0

	tests := []struct {
		name    string
		req     UpdateTitleRequest
		wantErr bool
	}{
		{name: "empty update", req: UpdateTitleRequest{}, wantErr: false},
		{name: "valid rating", req: UpdateTitleRequest{Rating: &validRating}, wantErr: false},
		{name: "empty title", req: UpdateTitleRequest{Title: &empty}, wantErr: true},
		{name: "bad rating", req: UpdateTitleRequest{Rating: &badRating}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestListTitlesFilter_Normalize(t *testing.T) {
	f := ListTitlesFilter{}
	f.Normalize()

	if f.Page != 1 {
		t.Errorf("expected page 1, got %d", f.Page)
	}
	if f.PerPage != 20 {
		t.Errorf("expected per_page 20, got %d", f.PerPage)
	}
	if f.Sort != "created_at" {
		t.Errorf("expected sort created_at, got %s", f.Sort)
	}
}

func TestListTitlesFilter_ValidSort(t *testing.T) {
	tests := []struct {
		sort  string
		valid bool
	}{
		{"created_at", true},
		{"title", true},
		{"release_year", true},
		{"rating", true},
		{"invalid", false},
		{"", false},
	}

	for _, tt := range tests {
		f := ListTitlesFilter{Sort: tt.sort}
		if got := f.ValidSort(); got != tt.valid {
			t.Errorf("ValidSort(%q) = %v, want %v", tt.sort, got, tt.valid)
		}
	}
}

func TestTitleKind_Valid(t *testing.T) {
	tests := []struct {
		kind  TitleKind
		valid bool
	}{
		{KindMovie, true},
		{KindSeries, true},
		{"documentary", false},
		{"", false},
	}

	for _, tt := range tests {
		if got := tt.kind.Valid(); got != tt.valid {
			t.Errorf("TitleKind(%q).Valid() = %v, want %v", tt.kind, got, tt.valid)
		}
	}
}
