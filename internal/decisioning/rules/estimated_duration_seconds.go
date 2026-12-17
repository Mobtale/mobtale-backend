package rules

const millisecondsPerSecond = 1000

// EstimatedDurationSeconds is the video length rounded up to whole seconds,
// at least one.
func EstimatedDurationSeconds(videoDurationMs int) int {
	return max((videoDurationMs+millisecondsPerSecond-1)/millisecondsPerSecond, 1)
}
