package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

type integrationStatusBody struct {
	AppID        string    `json:"appId"`
	AppName      string    `json:"appName"`
	Environment  string    `json:"environment"`
	Platform     string    `json:"platform"`
	SDKVersion   string    `json:"sdkVersion"`
	LastEventAt  time.Time `json:"lastEventAt"`
	RecentEvents int64     `json:"recentEvents"`
}

func newIntegrationStatusBody(s models.IntegrationStatus) integrationStatusBody {
	return integrationStatusBody{
		AppID: s.AppID, AppName: s.AppName, Environment: s.Environment, Platform: s.Platform,
		SDKVersion: s.SDKVersion, LastEventAt: s.LastEventAt, RecentEvents: s.RecentEvents,
	}
}
