package models

// EarningsReport is a publisher's share by day, placement and campaign in
// Rows, added up per day in Days, per placement in Placements, and in Totals.
// Impressions counts the gigs shown in the same scope, for earnings per
// thousand impressions.
type EarningsReport struct {
	Filter      SummaryFilter
	Rows        []DailyEarnings
	Days        []DayEarnings
	Placements  []PlacementEarnings
	Totals      EarningsCounts
	Impressions int64
}
