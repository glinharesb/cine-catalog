package config

import (
	"os"
	"time"
)

type Config struct {
	HTTPAddr     string
	DatabaseURL  string
	RedisAddr    string
	RedisPass    string
	CacheTTL     time.Duration
	ShutdownWait time.Duration
}

func Load() Config {
	return Config{
		HTTPAddr:     envOr("CINE_HTTP_ADDR", ":8080"),
		DatabaseURL:  envOr("CINE_DATABASE_URL", "postgres://cine:cine@localhost:5432/cine_catalog?sslmode=disable"),
		RedisAddr:    envOr("CINE_REDIS_ADDR", "localhost:6379"),
		RedisPass:    os.Getenv("CINE_REDIS_PASS"),
		CacheTTL:     envDuration("CINE_CACHE_TTL", 5*time.Minute),
		ShutdownWait: envDuration("CINE_SHUTDOWN_WAIT", 10*time.Second),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}
