package rules

// CreditsOf turns paise into whole credits, rounding toward zero.
func CreditsOf(paise, creditValuePaise int64) int64 {
	return paise / creditValuePaise
}
