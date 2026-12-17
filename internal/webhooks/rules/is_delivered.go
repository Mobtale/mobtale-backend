package rules

// IsDelivered says whether a response status means the partner took the event.
func IsDelivered(statusCode int) bool {
	return statusCode >= 200 && statusCode < 300
}
