package handlers

import "net/http"

// BlockedBrands is GET /v1/dashboard/blocked-brands.
func (d *Dashboard) BlockedBrands(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	d.writePublisherBlockedBrands(w, r, publisherID)
}
