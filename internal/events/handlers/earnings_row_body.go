package handlers

type earningsRowBody struct {
	Day           string `json:"day"`
	AppID         string `json:"appId"`
	AppName       string `json:"appName"`
	PlacementID   string `json:"placementId"`
	PlacementName string `json:"placementName"`
	Environment   string `json:"environment"`
	CampaignID    string `json:"campaignId"`
	CampaignName  string `json:"campaignName"`
	BrandName     string `json:"brandName"`
	earningsCountsBody
}
