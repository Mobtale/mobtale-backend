package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

// ListPublishers is GET /v1/admin/publishers.
func (a *Admin) ListPublishers(w http.ResponseWriter, r *http.Request) {
	limit, ok := readLimit(w, r)
	if !ok {
		return
	}
	page, err := a.tenancy.ListPublishers(r.Context(), models.PageRequest{After: r.URL.Query().Get("after"), Limit: limit})
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[publisherResponse]{Items: mapEach(page.Publishers, newPublisherResponse), NextAfter: page.NextAfter})
}
