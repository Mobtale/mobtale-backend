package models

// EarningsReport is a publisher's share by day, placement and campaign in
// Rows, added up per day in Days, per placement in Placements, and in Totals.
type EarningsReport struct {
	Filter     SummaryFilter
	Rows       []DailyEarnings
	Days       []DayEarnings
	Placements []PlacementEarnings
	Totals     EarningsCounts
}
