package pilot

import (
	"context"
	"net/http"
	"time"
)

// The seeded campaign starts a little in the past so it serves at once, and
// ends a day later in case a run is left behind; the pilot ends it itself.
const (
	campaignStartLead = time.Minute
	campaignLength    = 24 * time.Hour
	pilotVideoHeight  = 480
)

// Seed creates a brand, a publisher with one app, placement and live API
// secret, and a funded, approved Video Poll campaign on that placement.
func (r *Run) Seed(ctx context.Context) error {
	var brand struct {
		BrandID string `json:"brandId"`
	}
	if err := r.admin(ctx, http.MethodPost, "/v1/admin/brands", map[string]any{"name": "Pilot brand " + r.runID}, http.StatusCreated, &brand); err != nil {
		return err
	}
	r.brandID = brand.BrandID

	var publisher struct {
		PublisherID string `json:"publisherId"`
	}
	if err := r.admin(ctx, http.MethodPost, "/v1/admin/publishers", map[string]any{"name": "Pilot publisher " + r.runID}, http.StatusCreated, &publisher); err != nil {
		return err
	}
	r.publisherID = publisher.PublisherID

	var app struct {
		AppID string `json:"appId"`
	}
	appBody := map[string]any{"name": "Pilot app " + r.runID, "platform": pilotPlatform}
	if err := r.admin(ctx, http.MethodPost, "/v1/admin/publishers/"+r.publisherID+"/apps", appBody, http.StatusCreated, &app); err != nil {
		return err
	}
	r.appID = app.AppID

	var placement struct {
		PlacementID string `json:"placementId"`
	}
	placementBody := map[string]any{"name": "Pilot rewards wall", "gigTypes": []string{"video_poll"}}
	if err := r.admin(ctx, http.MethodPost, "/v1/admin/apps/"+r.appID+"/placements", placementBody, http.StatusCreated, &placement); err != nil {
		return err
	}
	r.placementID = placement.PlacementID

	var credential struct {
		Secret string `json:"secret"`
	}
	if err := r.admin(ctx, http.MethodPost, "/v1/admin/apps/"+r.appID+"/api-credentials", map[string]any{"environment": "live"}, http.StatusCreated, &credential); err != nil {
		return err
	}
	r.secret = credential.Secret

	return r.seedCampaign(ctx)
}

func (r *Run) seedCampaign(ctx context.Context) error {
	now := r.now().UTC()
	body := map[string]any{
		"brandId":       r.brandID,
		"name":          "Pilot campaign " + r.runID,
		"gigType":       "video_poll",
		"pricePaise":    r.settings.PricePaise,
		"rewardCredits": r.settings.RewardCredits,
		"startsAt":      now.Add(-campaignStartLead).Format(time.RFC3339),
		"endsAt":        now.Add(campaignLength).Format(time.RFC3339),
		"placementIds":  []string{r.placementID},
		"creative": map[string]any{
			"durationMs":   r.settings.VideoDuration.Milliseconds(),
			"thumbnailUrl": r.settings.CreativeBaseURL + "/thumb.jpg",
			"renditions":   []map[string]any{{"heightPx": pilotVideoHeight, "url": r.settings.CreativeBaseURL + "/480.mp4"}},
		},
		"poll": map[string]any{"question": "Would you try it?", "options": []string{"Yes", "No"}},
	}
	var campaign struct {
		CampaignID string `json:"campaignId"`
	}
	if err := r.admin(ctx, http.MethodPost, "/v1/admin/campaigns", body, http.StatusCreated, &campaign); err != nil {
		return err
	}
	r.campaignID = campaign.CampaignID

	base := "/v1/admin/campaigns/" + r.campaignID
	fund := map[string]any{"amountPaise": r.settings.FundPaise, "idempotencyKey": "pilot-fund-" + r.runID}
	if err := r.admin(ctx, http.MethodPost, base+"/fund", fund, http.StatusOK, nil); err != nil {
		return err
	}
	return r.admin(ctx, http.MethodPost, base+"/approve", nil, http.StatusOK, nil)
}
