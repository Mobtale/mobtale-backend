package config

// Credits describe the one partner-scoped credit type of the pilot. Its value
// and the publisher's share are not decided yet; the defaults assume 1 credit
// = Rs 1 and half of the price left after the user's reward.
type Credits struct {
	ValuePaise                int64
	Name                      string
	IconURL                   string
	PublisherShareBasisPoints int
	HistoryPageSizeDefault    int
	HistoryPageSizeMax        int
}
