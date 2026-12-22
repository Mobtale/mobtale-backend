package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithoutNullCharacters(t *testing.T) {
	reached := false
	h := WithoutNullCharacters(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
	}))
	for _, c := range []struct {
		target string
		want   int
	}{
		{"/v1/dashboard/support-tickets/tkt_1", http.StatusOK},
		{"/v1/dashboard/support-tickets/tkt%001", http.StatusBadRequest},
		{"/v1/dashboard/reports/audience?appId=%00", http.StatusBadRequest},
		{"/v1/dashboard/reports/audience?app%00Id=1", http.StatusBadRequest},
		{"/v1/dashboard/reports/audience?appId=%2500", http.StatusOK},
	} {
		reached = false
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.target, nil))
		if rec.Code != c.want || reached != (c.want == http.StatusOK) {
			t.Errorf("%s: status %d, reached %v", c.target, rec.Code, reached)
		}
	}
}
