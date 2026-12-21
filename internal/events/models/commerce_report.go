package models

// CommerceReport is what a publisher's users bought with credits in Filter,
// counted on the business day each redemption was confirmed.
type CommerceReport struct {
	Filter SummaryFilter
	Days   []DayCommerce
	Totals CommerceCounts
}
