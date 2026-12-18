package routes_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// doFile sends a request whose answer may not be JSON, checks it against the
// contract and returns what came back.
func (s *testServer) doFile(method, path, bearer string) *httptest.ResponseRecorder {
	s.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(""))
	req.Header.Set("Authorization", "Bearer "+bearer)
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	s.checkAgainstContract(req, rec)
	return rec
}

// dashboardTokens are the tokens of one brand's and one publisher's users,
// and of a second brand and publisher that must see none of their rows.
type dashboardTokens struct {
	brand, publisher, otherBrand, otherPublisher string
}

func (s *testServer) mustDashboardTokens(targets adTargets) dashboardTokens {
	s.t.Helper()
	otherBrandID := s.mustCreate("/v1/admin/brands", `{"name":"Lime Pop"}`, "brandId")
	otherPublisherID := s.mustCreate("/v1/admin/publishers", `{"name":"Kartly"}`, "publisherId")
	var tokens dashboardTokens
	_, tokens.brand = s.mustDashboardUser(`{"name":"Mango team","role":"brand","brandId":"` + targets.brandID + `"}`)
	_, tokens.publisher = s.mustDashboardUser(`{"name":"Shoply team","role":"publisher","publisherId":"` + targets.publisherID + `"}`)
	_, tokens.otherBrand = s.mustDashboardUser(`{"name":"Lime team","role":"brand","brandId":"` + otherBrandID + `"}`)
	_, tokens.otherPublisher = s.mustDashboardUser(`{"name":"Kartly team","role":"publisher","publisherId":"` + otherPublisherID + `"}`)
	return tokens
}

// mustRolledUpEvents serves the targets' user a gig, sends an SDK start and
// an impression of the gig, and rolls the events up. It returns the
// campaign's id.
func (s *testServer) mustRolledUpEvents(targets adTargets) string {
	s.t.Helper()
	campaignID := s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	ad := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`"}`)
	if ad.Status != http.StatusOK {
		s.t.Fatalf("ad request: %d %v", ad.Status, ad.Body)
	}
	deliveryID := ad.Body["gigs"].([]any)[0].(map[string]any)["deliveryId"].(string)
	sent := s.sendEvents(targets.sessionToken, `{"events":[
		{"eventId":"e-1","sequence":1,"name":"sdk_initialized","occurredAt":"2026-12-17T12:00:00Z"},
		{"eventId":"e-2","sequence":2,"name":"gig_impression","occurredAt":"2026-12-17T12:00:01Z","deliveryId":"`+deliveryID+`"}
	]}`)
	if sent.Status != http.StatusAccepted {
		s.t.Fatalf("send events: %d %v", sent.Status, sent.Body)
	}
	if _, err := s.events.RollUpEvents(context.Background(), time.Now(), time.Hour); err != nil {
		s.t.Fatal(err)
	}
	return campaignID
}

func rowNames(t *testing.T, res testResponse) []string {
	t.Helper()
	if res.Status != http.StatusOK {
		t.Fatalf("report: %d %v", res.Status, res.Body)
	}
	var names []string
	for _, row := range res.Body["rows"].([]any) {
		names = append(names, row.(map[string]any)["name"].(string))
	}
	return names
}

func TestDashboardReportsShowEachRoleOnlyItsOwnRows(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	campaignID := s.mustRolledUpEvents(targets)
	tokens := s.mustDashboardTokens(targets)
	today := time.Now().UTC().Format("2006-01-02")
	report := func(token, extra string) []string {
		t.Helper()
		return rowNames(t, s.do(http.MethodGet, "/v1/dashboard/reports/events?from="+today+"&to="+today+extra, token, ""))
	}

	// The brand sees its campaign's impression, not the app's SDK start,
	// even when it names another brand or publisher.
	for _, extra := range []string{"", "&brandId=brd_someone_else", "&publisherId=" + targets.publisherID} {
		if got := report(tokens.brand, extra); len(got) != 1 || got[0] != "gig_impression" {
			t.Errorf("brand%s: got %v, want only gig_impression", extra, got)
		}
	}
	if got := report(tokens.publisher, "&publisherId=pub_someone_else"); len(got) != 2 {
		t.Errorf("publisher: got %v, want its app's two rows", got)
	}
	if got := report(tokens.otherBrand, "&brandId="+targets.brandID+"&campaignId="+campaignID); len(got) != 0 {
		t.Errorf("another brand naming this one: got %v, want nothing", got)
	}
	if got := report(tokens.otherPublisher, "&publisherId="+targets.publisherID); len(got) != 0 {
		t.Errorf("another publisher naming this one: got %v, want nothing", got)
	}
	if got := report(testAdminToken, "&appId="+targets.appID); len(got) != 2 {
		t.Errorf("super admin: got %v, want the app's two rows", got)
	}
	if got := report(testAdminToken, "&appId="+targets.appID+"&brandId="+targets.brandID); len(got) != 1 {
		t.Errorf("super admin by brand: got %v, want the campaign's row", got)
	}

	wantError(t, s.do(http.MethodGet, "/v1/dashboard/reports/events?from=yesterday&to="+today, tokens.brand, ""), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/reports/events?from="+today+"&to="+today, "wrong-token", ""), http.StatusUnauthorized, "INVALID_ADMIN_TOKEN")
}

func TestDashboardPerformanceHidesMoneyFromPublishers(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	campaignID := s.mustRolledUpEvents(targets)
	tokens := s.mustDashboardTokens(targets)
	today := time.Now().UTC().Format("2006-01-02")
	performance := func(token, extra string) testResponse {
		t.Helper()
		res := s.do(http.MethodGet, "/v1/dashboard/reports/performance?from="+today+"&to="+today+extra, token, "")
		if res.Status != http.StatusOK {
			t.Fatalf("performance%s: %d %v", extra, res.Status, res.Body)
		}
		return res
	}

	brand := performance(tokens.brand, "&brandId=brd_someone_else")
	rows := brand.Body["rows"].([]any)
	if len(rows) != 1 {
		t.Fatalf("brand rows %v, want its one campaign", rows)
	}
	row := rows[0].(map[string]any)
	if row["campaignId"] != campaignID || row["served"] != 1.0 || row["impressions"] != 1.0 || row["spentPaise"] != 0.0 {
		t.Errorf("brand row %v, want one served and one impression with nothing spent", row)
	}
	if _, ok := row["cpvePaise"]; ok {
		t.Errorf("brand row %v has a cost per verified engagement with nothing verified", row)
	}

	publisher := performance(tokens.publisher, "")
	totals := publisher.Body["totals"].(map[string]any)
	if totals["served"] != 1.0 {
		t.Errorf("publisher totals %v, want one served", totals)
	}
	if _, ok := totals["spentPaise"]; ok {
		t.Errorf("publisher totals %v show spend", totals)
	}
	if got := performance(tokens.otherPublisher, "&publisherId="+targets.publisherID).Body["rows"].([]any); len(got) != 0 {
		t.Errorf("another publisher naming this one: got %v, want nothing", got)
	}

	wantError(t, s.do(http.MethodGet, "/v1/dashboard/reports/performance?from="+today+"&to=2020-01-01", tokens.brand, ""), http.StatusBadRequest, "INVALID_REQUEST")
}

func TestDashboardExportsTheSameRowsAsCSV(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	campaignID := s.mustRolledUpEvents(targets)
	tokens := s.mustDashboardTokens(targets)
	today := time.Now().UTC().Format("2006-01-02")

	rec := s.doFile(http.MethodGet, "/v1/dashboard/reports/events/export?from="+today+"&to="+today, tokens.brand)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("export: %d %s %q", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}
	if got, want := rec.Header().Get("Content-Disposition"), `attachment; filename="events-`+today+`-`+today+`.csv"`; got != want {
		t.Errorf("Content-Disposition %q, want %q", got, want)
	}
	lines := strings.Split(strings.TrimSuffix(rec.Body.String(), "\n"), "\n")
	want := today + "," + targets.publisherID + "," + targets.appID + ",live," + campaignID + ",gig_impression,1,1,1"
	if len(lines) != 2 || lines[0] != "day,publisherId,appId,environment,campaignId,name,events,users,sessions" || lines[1] != want {
		t.Errorf("export lines %q, want the header and %q", lines, want)
	}

	if rec := s.doFile(http.MethodGet, "/v1/dashboard/reports/events/export?from="+today+"&to=2020-01-01", tokens.publisher); rec.Code != http.StatusBadRequest {
		t.Errorf("backwards range: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDashboardCampaignsAreTheBrandsOwn(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	campaignID := s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	tokens := s.mustDashboardTokens(targets)
	ids := func(res testResponse) []string {
		t.Helper()
		if res.Status != http.StatusOK {
			t.Fatalf("campaigns: %d %v", res.Status, res.Body)
		}
		var got []string
		for _, item := range res.Body["items"].([]any) {
			got = append(got, item.(map[string]any)["campaignId"].(string))
		}
		return got
	}

	if got := ids(s.do(http.MethodGet, "/v1/dashboard/campaigns", tokens.brand, "")); len(got) != 1 || got[0] != campaignID {
		t.Errorf("brand: got %v, want %s", got, campaignID)
	}
	if got := ids(s.do(http.MethodGet, "/v1/dashboard/campaigns?brandId="+targets.brandID, tokens.otherBrand, "")); len(got) != 0 {
		t.Errorf("another brand naming this one: got %v, want nothing", got)
	}
	if got := ids(s.do(http.MethodGet, "/v1/dashboard/campaigns?brandId="+targets.brandID, testAdminToken, "")); len(got) != 1 {
		t.Errorf("super admin by brand: got %v, want the one campaign", got)
	}
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/campaigns", tokens.publisher, ""), http.StatusForbidden, "FORBIDDEN")
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/campaigns?limit=0", tokens.brand, ""), http.StatusBadRequest, "INVALID_REQUEST")
}

func TestDashboardEarningsAreThePublishersOwn(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	tokens := s.mustDashboardTokens(targets)

	res := s.do(http.MethodGet, "/v1/dashboard/earnings", tokens.publisher, "")
	if res.Status != http.StatusOK || res.Body["publisherId"] != targets.publisherID || res.Body["owedPaise"] != 0.0 {
		t.Fatalf("publisher earnings: %d %v", res.Status, res.Body)
	}
	for name, token := range map[string]string{"brand": tokens.brand, "super admin": testAdminToken} {
		if res := s.do(http.MethodGet, "/v1/dashboard/earnings", token, ""); res.Status != http.StatusForbidden {
			t.Errorf("%s: got %d %v, want 403", name, res.Status, res.Body)
		}
	}
}
