package handlers

import "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"

type partnerConfigResponse struct {
	PartnerID       string              `json:"partnerId"`
	Environment     string              `json:"environment"`
	MinSDKVersion   string              `json:"minSdkVersion"`
	CacheTTLSeconds int                 `json:"cacheTtlSeconds"`
	Credit          creditResponse      `json:"credit"`
	Theme           themeResponse       `json:"theme"`
	Caps            capsResponse        `json:"caps"`
	Placements      []placementResponse `json:"placements"`
	BlockedBrandIDs []string            `json:"blockedBrandIds"`
}

func newPartnerConfigResponse(c models.PartnerConfig) partnerConfigResponse {
	placements := make([]placementResponse, 0, len(c.Placements))
	for _, p := range c.Placements {
		placements = append(placements, newPlacementResponse(p))
	}
	return partnerConfigResponse{
		PartnerID:       c.PartnerID,
		Environment:     c.Environment,
		MinSDKVersion:   c.MinSDKVersion,
		CacheTTLSeconds: int(c.CacheTTL.Seconds()),
		Credit:          newCreditResponse(c.Credit),
		Theme:           newThemeResponse(c.Theme),
		Caps:            capsResponse{DailyCompletions: c.DailyCompletionCap},
		Placements:      placements,
		BlockedBrandIDs: c.BlockedBrandIDs,
	}
}
