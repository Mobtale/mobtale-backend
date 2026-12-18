package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

// ListBrands is GET /v1/admin/brands.
func (a *Admin) ListBrands(w http.ResponseWriter, r *http.Request) {
	limit, ok := readLimit(w, r)
	if !ok {
		return
	}
	page, err := a.tenancy.ListBrands(r.Context(), models.PageRequest{After: r.URL.Query().Get("after"), Limit: limit})
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[brandResponse]{Items: mapEach(page.Brands, newBrandResponse), NextAfter: page.NextAfter})
}
