package config

import "time"

type Events struct {
	// MaxBatchEvents is the most events one POST /v1/events:batch may carry.
	MaxBatchEvents          int
	MaxPropertiesBytes      int
	MaxPropertyKeys         int
	MaxPropertyStringLength int
	// One SDK session may send at most SessionLimit events in any RateWindow.
	RateWindow   time.Duration
	SessionLimit int
	// MaxSummaryDays is the longest date range one admin request for daily
	// event summaries may cover.
	MaxSummaryDays int
}
