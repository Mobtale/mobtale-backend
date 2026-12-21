package handlers

import "net/http"

// UnblockCategory is DELETE /v1/dashboard/blocked-categories/{category}.
func (d *Dashboard) UnblockCategory(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	blocked, err := d.tenancy.UnblockCategory(r.Context(), publisherID, r.PathValue("category"))
	if err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	writeBlockedCategories(w, blocked)
}
