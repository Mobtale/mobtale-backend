package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Me is GET /v1/dashboard/me: who the token belongs to and what it may see.
func (d *Dashboard) Me(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFrom(r.Context())
	httpx.WriteJSON(w, http.StatusOK, newActorResponse(actor))
}
