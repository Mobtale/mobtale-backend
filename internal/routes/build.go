package routes

import (
	"log/slog"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/handlers"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func Build(log *slog.Logger, deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	health := handlers.NewHealth(deps.Pool, deps.ReadinessTimeout)
	mux.HandleFunc("GET /healthz", health.Live)
	mux.HandleFunc("GET /readyz", health.Ready)

	return httpx.WithRecover(log, httpx.WithRequestID(httpx.WithAccessLog(log, mux)))
}
