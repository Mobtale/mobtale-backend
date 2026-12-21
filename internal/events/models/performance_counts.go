package models

// PerformanceCounts is one step of the funnel after another: deliveries
// served, gig impressions, engagements started, then verified and not
// reversed. Reversed counts verified engagements reversed since, and Rejected
// the completions verification refused. SpentPaise
// is what the verified engagements cost their brands, refunds left out.
type PerformanceCounts struct {
	Served      int64
	Impressions int64
	Starts      int64
	Verified    int64
	Reversed    int64
	Rejected    int64
	SpentPaise  int64
}
