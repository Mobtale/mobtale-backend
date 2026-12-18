package routes_test

import (
	"net/http"
	"strconv"
	"testing"
)

// mustDashboardUser makes a dashboard user with the bootstrap token and
// returns its id and token.
func (s *testServer) mustDashboardUser(rawBody string) (userID, token string) {
	s.t.Helper()
	res := s.do(http.MethodPost, "/v1/admin/dashboard-users", testAdminToken, rawBody)
	if res.Status != http.StatusCreated {
		s.t.Fatalf("create dashboard user: %d %v", res.Status, res.Body)
	}
	return res.Body["user"].(map[string]any)["id"].(string), res.Body["token"].(string)
}

// auditOf lists the audit entries of one actor, newest first.
func (s *testServer) auditOf(actorID string) []map[string]any {
	s.t.Helper()
	res := s.do(http.MethodGet, "/v1/admin/audit-log?actorId="+actorID+"&limit=50", testAdminToken, "")
	if res.Status != http.StatusOK {
		s.t.Fatalf("audit log: %d %v", res.Status, res.Body)
	}
	var entries []map[string]any
	for _, e := range res.Body["items"].([]any) {
		entries = append(entries, e.(map[string]any))
	}
	return entries
}

// clearEmergencyStop clears any stop now and when the test ends, since a
// stop left active would empty every later ad request.
func (s *testServer) clearEmergencyStop() {
	s.t.Helper()
	clear := func() {
		if res := s.do(http.MethodPost, "/v1/admin/emergency-stop/clear", testAdminToken, ""); res.Status != http.StatusOK {
			s.t.Errorf("clear emergency stop: %d %v", res.Status, res.Body)
		}
	}
	clear()
	s.t.Cleanup(clear)
}

func TestDashboardUsersAreLimitedByRole(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	brandID := s.mustCreate("/v1/admin/brands", `{"name":"Mango Fizz"}`, "brandId")
	publisherID := s.mustCreate("/v1/admin/publishers", `{"name":"Shoply"}`, "publisherId")
	brandUserID, brandToken := s.mustDashboardUser(`{"name":"Mango team","role":"brand","brandId":"` + brandID + `"}`)
	_, publisherToken := s.mustDashboardUser(`{"name":"Shoply team","role":"publisher","publisherId":"` + publisherID + `"}`)
	_, opsToken := s.mustDashboardUser(`{"name":"Ops","role":"super_admin"}`)

	me := s.do(http.MethodGet, "/v1/dashboard/me", brandToken, "")
	if me.Status != http.StatusOK || me.Body["id"] != brandUserID || me.Body["role"] != "brand" || me.Body["brandId"] != brandID {
		t.Fatalf("brand me: %d %v", me.Status, me.Body)
	}
	if me := s.do(http.MethodGet, "/v1/dashboard/me", publisherToken, ""); me.Body["publisherId"] != publisherID || me.Body["role"] != "publisher" {
		t.Fatalf("publisher me: %v", me.Body)
	}
	if me := s.do(http.MethodGet, "/v1/dashboard/me", testAdminToken, ""); me.Body["id"] != "bootstrap" || me.Body["role"] != "super_admin" {
		t.Fatalf("bootstrap me: %v", me.Body)
	}

	for _, token := range []string{brandToken, publisherToken} {
		wantError(t, s.do(http.MethodGet, "/v1/admin/campaigns", token, ""), http.StatusForbidden, "FORBIDDEN")
		wantError(t, s.do(http.MethodPost, "/v1/admin/emergency-stop", token, `{"reason":"no"}`), http.StatusForbidden, "FORBIDDEN")
		wantError(t, s.do(http.MethodPost, "/v1/admin/dashboard-users", token, `{"name":"Me","role":"super_admin"}`), http.StatusForbidden, "FORBIDDEN")
	}
	if res := s.do(http.MethodPost, "/v1/admin/publishers", opsToken, `{"name":"Kartly"}`); res.Status != http.StatusCreated {
		t.Fatalf("a super admin user must use admin routes: %d %v", res.Status, res.Body)
	}

	disabled := s.do(http.MethodPost, "/v1/admin/dashboard-users/"+brandUserID+"/disable", opsToken, "")
	if disabled.Status != http.StatusOK || disabled.Body["disabledAt"] == nil {
		t.Fatalf("disable: %d %v", disabled.Status, disabled.Body)
	}
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/me", brandToken, ""), http.StatusUnauthorized, "INVALID_ADMIN_TOKEN")
	wantError(t, s.do(http.MethodPost, "/v1/admin/dashboard-users/dsh_missing/disable", opsToken, ""), http.StatusNotFound, "NOT_FOUND")

	list := s.do(http.MethodGet, "/v1/admin/dashboard-users?limit=1", opsToken, "")
	if list.Status != http.StatusOK || len(list.Body["items"].([]any)) != 1 || list.Body["nextAfter"] == nil {
		t.Fatalf("list: %d %v", list.Status, list.Body)
	}
	if _, leaked := list.Body["items"].([]any)[0].(map[string]any)["token"]; leaked {
		t.Fatal("a listed user must not show its token")
	}
}

func TestCreateDashboardUserRejectsBadInput(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	cases := []struct {
		name, body string
		status     int
		code       string
	}{
		{"bad JSON", `{`, http.StatusBadRequest, "INVALID_REQUEST"},
		{"unknown role", `{"name":"A","role":"owner"}`, http.StatusBadRequest, "INVALID_REQUEST"},
		{"brand without brandId", `{"name":"A","role":"brand"}`, http.StatusBadRequest, "INVALID_REQUEST"},
		{"super admin with publisherId", `{"name":"A","role":"super_admin","publisherId":"pub_1"}`, http.StatusBadRequest, "INVALID_REQUEST"},
		{"unknown brand", `{"name":"A","role":"brand","brandId":"brd_missing"}`, http.StatusNotFound, "NOT_FOUND"},
		{"unknown publisher", `{"name":"A","role":"publisher","publisherId":"pub_missing"}`, http.StatusNotFound, "NOT_FOUND"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantError(t, s.do(http.MethodPost, "/v1/admin/dashboard-users", testAdminToken, c.body), c.status, c.code)
		})
	}
	wantError(t, s.do(http.MethodGet, "/v1/admin/dashboard-users?limit=0", testAdminToken, ""), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodGet, "/v1/admin/audit-log?before=x", testAdminToken, ""), http.StatusBadRequest, "INVALID_REQUEST")
}

func TestAdminChangesAreAuditedWithWhoWhatAndWhen(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	opsID, opsToken := s.mustDashboardUser(`{"name":"Ops","role":"super_admin"}`)

	created := s.doWithHeaders(http.MethodPost, "/v1/admin/publishers", opsToken, `{"name":"Kartly"}`, map[string]string{"X-Request-ID": "req_audit_create"})
	if created.Status != http.StatusCreated {
		t.Fatalf("create: %d %v", created.Status, created.Body)
	}
	publisherID := created.Body["publisherId"].(string)
	wantError(t, s.do(http.MethodPost, "/v1/admin/publishers/"+publisherID+"/apps", opsToken, `{"name":""}`), http.StatusBadRequest, "INVALID_REQUEST")
	s.do(http.MethodGet, "/v1/admin/campaigns", opsToken, "")

	entries := s.auditOf(opsID)
	if len(entries) != 2 {
		t.Fatalf("want the two changes and not the read, got %v", entries)
	}
	failed, first := entries[0], entries[1]
	if first["method"] != "POST" || first["route"] != "/v1/admin/publishers" || first["status"] != float64(http.StatusCreated) ||
		first["requestId"] != "req_audit_create" || first["finishedAt"] == nil || len(first["target"].(map[string]any)) != 0 {
		t.Fatalf("create entry %v", first)
	}
	if failed["route"] != "/v1/admin/publishers/{publisherId}/apps" || failed["status"] != float64(http.StatusBadRequest) ||
		failed["target"].(map[string]any)["publisherId"] != publisherID {
		t.Fatalf("failed change must be recorded with its target and status: %v", failed)
	}

	_, brandToken := s.mustDashboardUser(`{"name":"Mango team","role":"brand","brandId":"` + s.mustCreate("/v1/admin/brands", `{"name":"Mango Fizz"}`, "brandId") + `"}`)
	before := len(s.auditOf("bootstrap"))
	s.do(http.MethodPost, "/v1/admin/publishers", brandToken, `{"name":"Sneaky"}`)
	s.do(http.MethodPost, "/v1/admin/publishers", "wrong-token", `{"name":"Sneaky"}`)
	if len(s.auditOf("bootstrap")) != before {
		t.Fatal("refused callers must not be recorded as the bootstrap token")
	}

	page := s.do(http.MethodGet, "/v1/admin/audit-log?actorId="+opsID+"&limit=1", testAdminToken, "")
	next, _ := page.Body["nextBefore"].(float64)
	if page.Status != http.StatusOK || len(page.Body["items"].([]any)) != 1 || next == 0 {
		t.Fatalf("first page: %v", page.Body)
	}
	rest := s.do(http.MethodGet, "/v1/admin/audit-log?actorId="+opsID+"&before="+strconv.FormatInt(int64(next), 10), testAdminToken, "")
	if items := rest.Body["items"].([]any); len(items) != 1 || items[0].(map[string]any)["route"] != "/v1/admin/publishers" {
		t.Fatalf("second page: %v", rest.Body)
	}
}

func TestEmergencyStopPausesAdRequestsUntilCleared(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	s.clearEmergencyStop()
	targets := s.mustAdTargets()
	s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	opsID, opsToken := s.mustDashboardUser(`{"name":"Ops","role":"super_admin"}`)

	wantError(t, s.do(http.MethodPost, "/v1/admin/emergency-stop", opsToken, `{"reason":"  "}`), http.StatusBadRequest, "INVALID_REQUEST")
	started := s.do(http.MethodPost, "/v1/admin/emergency-stop", opsToken, `{"reason":"Wrong creative is live"}`)
	if started.Status != http.StatusCreated || started.Body["active"] != true {
		t.Fatalf("start: %d %v", started.Status, started.Body)
	}
	stop := started.Body["latest"].(map[string]any)
	if stop["startedBy"] != opsID || stop["reason"] != "Wrong creative is live" {
		t.Fatalf("stop %v", stop)
	}
	again := s.do(http.MethodPost, "/v1/admin/emergency-stop", testAdminToken, `{"reason":"another"}`)
	if again.Status != http.StatusOK || again.Body["latest"].(map[string]any)["id"] != stop["id"] {
		t.Fatalf("second start must return the active stop: %d %v", again.Status, again.Body)
	}

	paused := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`"}`)
	if paused.Status != http.StatusOK || len(paused.Body["gigs"].([]any)) != 0 || paused.Body["emptyReason"] != "PAUSED" || paused.Body["retryAt"] == nil {
		t.Fatalf("ad request while stopped: %d %v", paused.Status, paused.Body)
	}
	if state := s.do(http.MethodGet, "/v1/admin/emergency-stop", opsToken, ""); state.Body["active"] != true {
		t.Fatalf("state: %v", state.Body)
	}

	cleared := s.do(http.MethodPost, "/v1/admin/emergency-stop/clear", opsToken, "")
	if cleared.Status != http.StatusOK || cleared.Body["active"] != false || cleared.Body["latest"].(map[string]any)["clearedBy"] != opsID {
		t.Fatalf("clear: %d %v", cleared.Status, cleared.Body)
	}
	served := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`"}`)
	if served.Status != http.StatusOK || len(served.Body["gigs"].([]any)) != 1 {
		t.Fatalf("ad request after clearing: %d %v", served.Status, served.Body)
	}

	routes := map[string]bool{}
	for _, e := range s.auditOf(opsID) {
		routes[e["route"].(string)] = true
	}
	if !routes["/v1/admin/emergency-stop"] || !routes["/v1/admin/emergency-stop/clear"] {
		t.Fatalf("stop and clear must be audited: %v", routes)
	}
}
