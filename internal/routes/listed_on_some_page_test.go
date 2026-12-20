package routes_test

// listedOnSomePage walks a nextAfter-paged admin list until it finds wantID.
func (s *testServer) listedOnSomePage(path, wantID string) bool {
	s.t.Helper()
	return s.listedOnSomePageAs(path, testAdminToken, wantID)
}
