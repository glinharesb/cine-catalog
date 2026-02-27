package cache

import (
	"context"
	"testing"
	"time"
)

func TestMemoryCache_SetGet(t *testing.T) {
	c := NewMemoryCache()
	ctx := context.Background()

	err := c.Set(ctx, "key1", []byte("value1"), time.Minute)
	if err != nil {
		t.Fatalf("Set: %v", err)
	}

	got, err := c.Get(ctx, "key1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if string(got) != "value1" {
		t.Errorf("got %q, want %q", string(got), "value1")
	}
}

func TestMemoryCache_Miss(t *testing.T) {
	c := NewMemoryCache()
	ctx := context.Background()

	_, err := c.Get(ctx, "nonexistent")
	if err != ErrCacheMiss {
		t.Errorf("expected ErrCacheMiss, got %v", err)
	}
}

func TestMemoryCache_TTLExpiry(t *testing.T) {
	c := NewMemoryCache()
	ctx := context.Background()

	err := c.Set(ctx, "key1", []byte("value1"), time.Millisecond)
	if err != nil {
		t.Fatalf("Set: %v", err)
	}

	time.Sleep(5 * time.Millisecond)

	_, err = c.Get(ctx, "key1")
	if err != ErrCacheMiss {
		t.Errorf("expected ErrCacheMiss after TTL, got %v", err)
	}
}

func TestMemoryCache_Delete(t *testing.T) {
	c := NewMemoryCache()
	ctx := context.Background()

	_ = c.Set(ctx, "key1", []byte("value1"), time.Minute)
	_ = c.Set(ctx, "key2", []byte("value2"), time.Minute)

	err := c.Delete(ctx, "key1")
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err = c.Get(ctx, "key1")
	if err != ErrCacheMiss {
		t.Errorf("expected ErrCacheMiss after delete, got %v", err)
	}

	got, err := c.Get(ctx, "key2")
	if err != nil || string(got) != "value2" {
		t.Errorf("key2 should still exist")
	}
}

func TestMemoryCache_DeleteByPrefix(t *testing.T) {
	c := NewMemoryCache()
	ctx := context.Background()

	_ = c.Set(ctx, "cine:title:1", []byte("t1"), time.Minute)
	_ = c.Set(ctx, "cine:title:2", []byte("t2"), time.Minute)
	_ = c.Set(ctx, "cine:genre:1", []byte("g1"), time.Minute)

	err := c.DeleteByPrefix(ctx, "cine:title:")
	if err != nil {
		t.Fatalf("DeleteByPrefix: %v", err)
	}

	_, err = c.Get(ctx, "cine:title:1")
	if err != ErrCacheMiss {
		t.Errorf("expected miss for title:1")
	}
	_, err = c.Get(ctx, "cine:title:2")
	if err != ErrCacheMiss {
		t.Errorf("expected miss for title:2")
	}

	got, err := c.Get(ctx, "cine:genre:1")
	if err != nil || string(got) != "g1" {
		t.Errorf("genre:1 should still exist")
	}
}

func TestKeyBuilders(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want string
	}{
		{"title key", TitleKey("abc"), "cine:title:abc"},
		{"title list key", TitleListKey("hash123"), "cine:titles:list:hash123"},
		{"episodes all", EpisodesKey("abc", 0), "cine:episodes:abc:all"},
		{"episodes season", EpisodesKey("abc", 2), "cine:episodes:abc:s2"},
		{"genres key", GenresKey(), "cine:genres"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.key != tt.want {
				t.Errorf("got %q, want %q", tt.key, tt.want)
			}
		})
	}
}

func TestHashFilter(t *testing.T) {
	h1 := HashFilter("kind=movie&page=1")
	h2 := HashFilter("kind=movie&page=2")
	h3 := HashFilter("kind=movie&page=1")

	if h1 == h2 {
		t.Error("different inputs should produce different hashes")
	}
	if h1 != h3 {
		t.Error("same input should produce same hash")
	}
	if len(h1) != 16 {
		t.Errorf("expected hash length 16, got %d", len(h1))
	}
}
