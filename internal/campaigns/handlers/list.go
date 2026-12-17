package handlers

import (
	"net/http"
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

type campaignPageResponse struct {
	Items      []campaignResponse `json:"items"`
	NextCursor string             `json:"nextCursor,omitempty"`
}

func (a *Admin) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	limit := 0
	if raw := query.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "limit must be a whole number of 1 or more", false)
			return
		}
		limit = parsed
	}
	page, err := a.campaigns.ListCampaigns(r.Context(), models.ListFilter{
		BrandID: query.Get("brandId"),
		Status:  query.Get("status"),
		Limit:   limit,
		Cursor:  query.Get("cursor"),
	})
	if err != nil {
		writeCampaignError(w, r, a.log, err)
		return
	}
	items := make([]campaignResponse, 0, len(page.Items))
	for _, c := range page.Items {
		items = append(items, newCampaignResponse(c))
	}
	httpx.WriteJSON(w, http.StatusOK, campaignPageResponse{Items: items, NextCursor: page.NextCursor})
}
