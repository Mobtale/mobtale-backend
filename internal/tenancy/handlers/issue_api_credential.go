package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (a *Admin) IssueAPICredential(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Environment string `json:"environment"`
	}
	if err := httpx.DecodeJSON(w, r, a.maxBodyBytes, &req); err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	issued, err := a.tenancy.IssueAPICredential(r.Context(), r.PathValue("appId"), req.Environment)
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusCreated, newIssuedCredentialResponse(issued))
}
