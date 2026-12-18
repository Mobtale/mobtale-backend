package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (d *Dashboard) writePublisherBlockedBrands(w http.ResponseWriter, r *http.Request, publisherID string) {
	brands, err := d.tenancy.BlockedBrands(r.Context(), publisherID)
	if err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, listResponse[publisherBlockedBrandResponse]{Items: mapEach(brands, newPublisherBlockedBrandResponse)})
}
