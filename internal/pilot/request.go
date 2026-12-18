package pilot

// Request is one API call. Body is sent as JSON when set. The call fails
// unless the answer has WantStatus.
type Request struct {
	Method     string
	Path       string
	Bearer     string
	Headers    map[string]string
	Body       any
	WantStatus int
}
