package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"

	"github.com/glinharesb/cine-catalog/internal/cache"
	"github.com/glinharesb/cine-catalog/internal/config"
	"github.com/glinharesb/cine-catalog/internal/handler"
	"github.com/glinharesb/cine-catalog/internal/metrics"
	"github.com/glinharesb/cine-catalog/internal/repository"
	"github.com/glinharesb/cine-catalog/internal/service"
)

func main() {
	cfg := config.Load()

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	// Database
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		slog.Error("open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx := context.Background()
	if err := db.PingContext(ctx); err != nil {
		slog.Error("ping database", "error", err)
		os.Exit(1)
	}

	if err := repository.Migrate(ctx, db); err != nil {
		slog.Error("run migrations", "error", err)
		os.Exit(1)
	}
	slog.Info("database ready")

	// Cache
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPass,
	})
	defer rdb.Close()

	var appCache cache.Cache
	if err := rdb.Ping(ctx).Err(); err != nil {
		slog.Warn("redis unavailable, using in-memory cache", "error", err)
		appCache = cache.NewMemoryCache()
	} else {
		appCache = cache.NewRedisCache(rdb)
		slog.Info("redis ready", "addr", cfg.RedisAddr)
	}

	// Repositories
	titleRepo := repository.NewPostgresTitle(db)
	episodeRepo := repository.NewPostgresEpisode(db)
	genreRepo := repository.NewPostgresGenre(db)

	// Services
	titleSvc := service.NewTitleService(titleRepo, appCache, cfg.CacheTTL)
	episodeSvc := service.NewEpisodeService(episodeRepo, appCache, cfg.CacheTTL)
	genreSvc := service.NewGenreService(genreRepo, appCache, cfg.CacheTTL)

	// Metrics
	m := metrics.New()

	// HTTP Handler
	h := handler.New(titleSvc, episodeSvc, genreSvc, m,
		func() error { return db.PingContext(ctx) },
		func() error { return rdb.Ping(ctx).Err() },
	)

	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      h.Router(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("server starting", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("listen", "error", err)
			os.Exit(1)
		}
	}()

	<-sigCtx.Done()
	slog.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownWait)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown", "error", err)
	}

	slog.Info("shutdown complete")
}
