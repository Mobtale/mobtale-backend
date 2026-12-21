package handlers

type integrationResponse struct {
	RecentWindowSeconds int64                   `json:"recentWindowSeconds"`
	Items               []integrationStatusBody `json:"items"`
}
