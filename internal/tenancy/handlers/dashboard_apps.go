package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Apps is GET /v1/dashboard/apps: the caller's publisher's apps and placements.
func (d *Dashboard) Apps(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	apps, err := d.tenancy.PublisherAppsWithPlacements(r.Context(), publisherID)
	if err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, listResponse[appWithPlacementsResponse]{Items: mapEach(apps, newAppWithPlacementsResponse)})
}
