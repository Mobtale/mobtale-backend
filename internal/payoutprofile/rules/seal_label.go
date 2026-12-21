package rules

// SealLabel ties a sealed value to its publisher and field.
func SealLabel(publisherID, field string) string {
	return "payout_profile:" + publisherID + ":" + field
}
