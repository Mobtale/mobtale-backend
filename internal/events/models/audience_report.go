package models

type AudienceReport struct {
	Filter SummaryFilter
	Days   []DailyAudience
	Totals AudienceTotals
}
