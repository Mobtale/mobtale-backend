package handlers

import "net/http"

// UnblockBrand is DELETE /v1/dashboard/blocked-brands/{brandId}.
func (d *Dashboard) UnblockBrand(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	if _, err := d.tenancy.UnblockBrand(r.Context(), publisherID, r.PathValue("brandId")); err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	d.writePublisherBlockedBrands(w, r, publisherID)
}
