package models

type EngagementSplit struct {
	PricePaise     int64
	UserCredits    int64
	PublisherShare int64
	MobtaleShare   int64
}

func (s EngagementSplit) AddsUp() bool {
	return s.UserCredits+s.PublisherShare+s.MobtaleShare == s.PricePaise
}
