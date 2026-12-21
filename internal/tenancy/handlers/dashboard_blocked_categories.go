package handlers

import "net/http"

// BlockedCategories is GET /v1/dashboard/blocked-categories.
func (d *Dashboard) BlockedCategories(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	blocked, err := d.tenancy.BlockedCategories(r.Context(), publisherID)
	if err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	writeBlockedCategories(w, blocked)
}
