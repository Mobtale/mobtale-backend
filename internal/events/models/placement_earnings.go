package models

type PlacementEarnings struct {
	AppID         string
	AppName       string
	PlacementID   string
	PlacementName string
	Counts        EarningsCounts
}
