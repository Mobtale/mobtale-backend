package models

type EarningsReport struct {
	Filter SummaryFilter
	Rows   []DailyEarnings
	Totals EarningsCounts
}
