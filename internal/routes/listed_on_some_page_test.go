package routes_test

import (
	"net/http"
	"net/url"
)

// listedOnSomePage walks a nextAfter-paged admin list until it finds wantID.
func (s *testServer) listedOnSomePage(path, wantID string) bool {
	s.t.Helper()
	after := ""
	for {
		res := s.do(http.MethodGet, path+"?limit=50&after="+url.QueryEscape(after), testAdminToken, "")
		if res.Status != http.StatusOK {
			s.t.Fatalf("GET %s: %d %v", path, res.Status, res.Body)
		}
		for _, item := range res.Body["items"].([]any) {
			for _, value := range item.(map[string]any) {
				if value == wantID {
					return true
				}
			}
		}
		next, ok := res.Body["nextAfter"].(string)
		if !ok {
			return false
		}
		after = next
	}
}
