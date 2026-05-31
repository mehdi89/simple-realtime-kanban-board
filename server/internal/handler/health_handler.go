package handler

import (
	"context"
	"net/http"

	"github.com/kanban/server/internal/httpx"
)

// pinger is satisfied by *pgxpool.Pool. Kept as an interface for testability.
type pinger interface {
	Ping(context.Context) error
}

type HealthHandler struct {
	db pinger
}

func NewHealthHandler(db pinger) *HealthHandler {
	return &HealthHandler{db: db}
}

// Healthz GET /healthz — liveness, no dependencies.
func (h *HealthHandler) Healthz(w http.ResponseWriter, _ *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Readyz GET /readyz — readiness, verifies the database is reachable.
func (h *HealthHandler) Readyz(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(r.Context()); err != nil {
		httpx.WriteErrorCode(w, http.StatusServiceUnavailable, "database unavailable", "not_ready")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
