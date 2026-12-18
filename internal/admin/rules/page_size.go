package rules

// PageSize uses the default when nothing was asked for and never goes above max.
func PageSize(requested, defaultSize, maxSize int) int {
	if requested <= 0 {
		return defaultSize
	}
	return min(requested, maxSize)
}
