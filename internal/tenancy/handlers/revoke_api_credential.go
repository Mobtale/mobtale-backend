package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (a *Admin) RevokeAPICredential(w http.ResponseWriter, r *http.Request) {
	credential, err := a.tenancy.RevokeAPICredential(r.Context(), r.PathValue("credentialId"))
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newCredentialResponse(credential))
}
