package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

type Health struct {
	pool             *pgxpool.Pool
	readinessTimeout time.Duration
}

func NewHealth(pool *pgxpool.Pool, readinessTimeout time.Duration) *Health {
	return &Health{pool: pool, readinessTimeout: readinessTimeout}
}

func (h *Health) Live(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Health) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.readinessTimeout)
	defer cancel()
	if err := h.pool.Ping(ctx); err != nil {
		httpx.WriteError(w, r, http.StatusServiceUnavailable, "NOT_READY", "database unreachable", true)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
