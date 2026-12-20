package handlers

type performanceRowBody struct {
	Day          string `json:"day"`
	PublisherID  string `json:"publisherId"`
	AppID        string `json:"appId"`
	AppName      string `json:"appName"`
	Environment  string `json:"environment"`
	CampaignID   string `json:"campaignId"`
	CampaignName string `json:"campaignName"`
	performanceCountsBody
}
