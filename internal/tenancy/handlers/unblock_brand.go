package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (a *Admin) UnblockBrand(w http.ResponseWriter, r *http.Request) {
	publisherID := r.PathValue("publisherId")
	ids, err := a.tenancy.UnblockBrand(r.Context(), publisherID, r.PathValue("brandId"))
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, blockedBrandsResponse{PublisherID: publisherID, BrandIDs: ids})
}
