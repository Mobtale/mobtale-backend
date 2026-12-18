package handlers

type performanceRowBody struct {
	Day         string `json:"day"`
	PublisherID string `json:"publisherId"`
	AppID       string `json:"appId"`
	Environment string `json:"environment"`
	CampaignID  string `json:"campaignId"`
	performanceCountsBody
}
