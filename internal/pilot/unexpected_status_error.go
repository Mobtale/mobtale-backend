package pilot

import "fmt"

type UnexpectedStatusError struct {
	Method     string
	Path       string
	Status     int
	WantStatus int
	Body       string
}

func (e *UnexpectedStatusError) Error() string {
	return fmt.Sprintf("%s %s: got %d, want %d: %s", e.Method, e.Path, e.Status, e.WantStatus, e.Body)
}
