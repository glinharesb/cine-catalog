package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/glinharesb/cine-catalog/internal/metrics"
)

// Metrics instruments HTTP requests with Prometheus metrics.
func Metrics(m *metrics.Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(rw, r)

			duration := time.Since(start).Seconds()
			path := normalizePath(r.URL.Path)

			m.HTTPRequestsTotal.WithLabelValues(r.Method, path, fmt.Sprintf("%d", rw.status)).Inc()
			m.HTTPRequestDuration.WithLabelValues(r.Method, path).Observe(duration)
		})
	}
}

// normalizePath replaces UUID segments with {id} to prevent high-cardinality labels.
func normalizePath(path string) string {
	// Simple normalization: replace UUID-like segments.
	result := make([]byte, 0, len(path))
	i := 0
	for i < len(path) {
		if path[i] == '/' {
			result = append(result, '/')
			i++
			// Check if the next segment looks like a UUID (32 hex + 4 dashes = 36 chars).
			j := i
			for j < len(path) && path[j] != '/' {
				j++
			}
			seg := path[i:j]
			if looksLikeUUID(seg) {
				result = append(result, "{id}"...)
				i = j
			}
		} else {
			result = append(result, path[i])
			i++
		}
	}
	return string(result)
}

func looksLikeUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
		} else {
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}
