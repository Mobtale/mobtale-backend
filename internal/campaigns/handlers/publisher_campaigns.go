package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Campaigns is GET /v1/dashboard/publisher-campaigns.
func (d *PublisherDashboard) Campaigns(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "only a publisher's own users may read this", false)
		return
	}
	list, err := listFilterFrom(r)
	if err != nil {
		writeCampaignError(w, r, d.log, err)
		return
	}
	filter := models.PublisherCampaignFilter{PublisherID: publisherID, Phase: r.URL.Query().Get("phase"), Limit: list.Limit, Cursor: list.Cursor}
	page, err := d.campaigns.PublisherCampaigns(r.Context(), filter, time.Now())
	if err != nil {
		writeCampaignError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newPublisherCampaignPageResponse(page))
}
