package models

// PerformanceReport is the campaign performance a viewer may see. Totals adds
// up Rows. ShowMoney is false for a publisher viewer, who is not shown what
// brands paid.
type PerformanceReport struct {
	Filter    SummaryFilter
	Rows      []DailyPerformance
	Totals    PerformanceCounts
	ShowMoney bool
}
