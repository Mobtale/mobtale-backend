package models

import "time"

// DailyDelivery is one placement's ad requests on one day.
type DailyDelivery struct {
	Day           time.Time
	AppID         string
	AppName       string
	PlacementID   string
	PlacementName string
	Environment   string
	Counts        DeliveryCounts
}
