package handlers

import "net/http"

// BlockBrand is PUT /v1/dashboard/blocked-brands/{brandId}.
func (d *Dashboard) BlockBrand(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	if _, err := d.tenancy.BlockBrand(r.Context(), publisherID, r.PathValue("brandId")); err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	d.writePublisherBlockedBrands(w, r, publisherID)
}
