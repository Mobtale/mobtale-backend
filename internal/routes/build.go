package routes

import (
	"log/slog"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/handlers"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	tenancyhandlers "github.com/Mobtale/mobtale-backend/internal/tenancy/handlers"
)

func Build(log *slog.Logger, deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	health := handlers.NewHealth(deps.Pool, deps.ReadinessTimeout)
	mux.HandleFunc("GET /healthz", health.Live)
	mux.HandleFunc("GET /readyz", health.Ready)

	partner := tenancyhandlers.NewPartner(deps.Tenancy, log)
	mux.Handle("GET /v1/partner/me", partner.RequireSecret(http.HandlerFunc(partner.Me)))

	if deps.AdminToken != "" {
		admin := tenancyhandlers.NewAdmin(deps.Tenancy, log, deps.MaxBodyBytes)
		adminOnly := func(h http.HandlerFunc) http.Handler { return tenancyhandlers.RequireAdminToken(deps.AdminToken, h) }
		mux.Handle("POST /v1/admin/brands", adminOnly(admin.CreateBrand))
		mux.Handle("POST /v1/admin/publishers", adminOnly(admin.CreatePublisher))
		mux.Handle("POST /v1/admin/publishers/{publisherId}/apps", adminOnly(admin.CreateApp))
		mux.Handle("POST /v1/admin/apps/{appId}/placements", adminOnly(admin.CreatePlacement))
		mux.Handle("POST /v1/admin/apps/{appId}/api-credentials", adminOnly(admin.IssueAPICredential))
		mux.Handle("POST /v1/admin/api-credentials/{credentialId}/revoke", adminOnly(admin.RevokeAPICredential))
	}

	return httpx.WithRecover(log, httpx.WithRequestID(httpx.WithAccessLog(log, mux)))
}
