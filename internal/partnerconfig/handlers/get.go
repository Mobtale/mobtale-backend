package handlers

import (
	"net/http"
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Get is GET /v1/partner/config. It is the same for everyone in one partner
// app, but only a session may read it, so shared caches must not keep it.
func (h *PartnerConfigs) Get(w http.ResponseWriter, r *http.Request) {
	requester, ok := h.requesterFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusUnauthorized, "SESSION_EXPIRED", "session token is missing, unknown or expired", false)
		return
	}
	config, err := h.configs.Get(r.Context(), requester)
	if err != nil {
		h.log.Error("partner config failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "unexpected error", false)
		return
	}
	// A failed deprecation notice must not cost the partner its config.
	if err := h.configs.NoteSDK(r.Context(), requester); err != nil {
		h.log.Warn("sdk deprecation notice failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
	}
	w.Header().Set("Cache-Control", "private, max-age="+strconv.Itoa(int(config.CacheTTL.Seconds())))
	httpx.WriteJSON(w, http.StatusOK, newPartnerConfigResponse(config))
}
