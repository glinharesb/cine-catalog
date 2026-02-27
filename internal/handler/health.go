package handler

import "net/http"

// HealthHandler provides health check endpoints.
type HealthHandler struct {
	dbPing    func() error
	cachePing func() error
}

// Healthz is a liveness probe. Always returns 200 if the process is running.
func (h *HealthHandler) Healthz(w http.ResponseWriter, _ *http.Request) {
	respond(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Readyz is a readiness probe. Returns 200 only if all dependencies are reachable.
func (h *HealthHandler) Readyz(w http.ResponseWriter, _ *http.Request) {
	checks := map[string]string{}
	healthy := true

	if err := h.dbPing(); err != nil {
		checks["database"] = err.Error()
		healthy = false
	} else {
		checks["database"] = "ok"
	}

	if err := h.cachePing(); err != nil {
		checks["cache"] = err.Error()
		healthy = false
	} else {
		checks["cache"] = "ok"
	}

	if healthy {
		respond(w, http.StatusOK, checks)
	} else {
		respond(w, http.StatusServiceUnavailable, checks)
	}
}
