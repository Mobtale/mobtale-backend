package models

// DeliveryReport is a publisher's ad requests by day and placement. Totals adds up Rows.
type DeliveryReport struct {
	Filter SummaryFilter
	Rows   []DailyDelivery
	Totals DeliveryCounts
}
