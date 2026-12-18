package pilot

import "testing"

func TestUnexpectedStatusErrorSaysWhatCameBack(t *testing.T) {
	err := &UnexpectedStatusError{Method: "GET", Path: "/v1/x", Status: 404, WantStatus: 200, Body: `{"code":"NOT_FOUND"}`}
	if got := err.Error(); got != `GET /v1/x: got 404, want 200: {"code":"NOT_FOUND"}` {
		t.Fatalf("Error() = %q", got)
	}
}
