package handlers

type deliveryRowBody struct {
	Day           string `json:"day"`
	AppID         string `json:"appId"`
	AppName       string `json:"appName"`
	PlacementID   string `json:"placementId"`
	PlacementName string `json:"placementName"`
	Environment   string `json:"environment"`
	deliveryCountsBody
}
