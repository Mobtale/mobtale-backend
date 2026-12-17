package rules

// HasReachedCap says whether count completions already use up cap.
func HasReachedCap(count, cap int) bool {
	return count >= cap
}
