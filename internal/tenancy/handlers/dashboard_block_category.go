package handlers

import "net/http"

// BlockCategory is PUT /v1/dashboard/blocked-categories/{category}.
func (d *Dashboard) BlockCategory(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	blocked, err := d.tenancy.BlockCategory(r.Context(), publisherID, r.PathValue("category"))
	if err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	writeBlockedCategories(w, blocked)
}
