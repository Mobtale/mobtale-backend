package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

// Brands is GET /v1/dashboard/brands: brand ids and names to pick from.
func (d *Dashboard) Brands(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.publisherFrom(r.Context()); !ok {
		writeNotPublisher(w, r)
		return
	}
	limit, ok := readLimit(w, r)
	if !ok {
		return
	}
	page, err := d.tenancy.ListBrands(r.Context(), models.PageRequest{After: r.URL.Query().Get("after"), Limit: limit})
	if err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[brandChoiceResponse]{Items: mapEach(page.Brands, newBrandChoiceResponse), NextAfter: page.NextAfter})
}
