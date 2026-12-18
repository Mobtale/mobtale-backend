package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func writeNotPublisher(w http.ResponseWriter, r *http.Request) {
	httpx.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "only a publisher's dashboard users manage its webhook endpoints", false)
}
