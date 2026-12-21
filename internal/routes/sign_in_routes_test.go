package routes_test

import (
	"net/http"
	"testing"
	"time"
)

func TestAnOwnerSignsInAndRunsTheirTeam(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	stamp := time.Now().Format("150405.000000")
	ownerEmail := "owner" + stamp + "@shoply.in"

	invited := s.do(http.MethodPost, "/v1/admin/invites", testAdminToken, `{"name":"Priya","email":"`+ownerEmail+`","role":"publisher","publisherId":"`+targets.publisherID+`"}`)
	if invited.Status != http.StatusCreated || invited.Body["inviteCode"] == nil || invited.Body["user"].(map[string]any)["teamRole"] != "owner" {
		t.Fatalf("invite: %d %v", invited.Status, invited.Body)
	}
	code := invited.Body["inviteCode"].(string)
	wantError(t, s.do(http.MethodPost, "/v1/admin/invites", testAdminToken, `{"name":"Again","email":"`+ownerEmail+`","role":"publisher","publisherId":"`+targets.publisherID+`"}`), http.StatusConflict, "EMAIL_TAKEN")
	wantError(t, s.do(http.MethodPost, "/v1/auth/accept-invite", "", `{"email":"`+ownerEmail+`","inviteCode":"WRONG-CODE-0000","password":"priya's password"}`), http.StatusUnauthorized, "INVALID_INVITE")

	accepted := s.do(http.MethodPost, "/v1/auth/accept-invite", "", `{"email":"`+ownerEmail+`","inviteCode":"`+code+`","password":"priya's password"}`)
	if accepted.Status != http.StatusOK || accepted.Body["sessionToken"] == nil {
		t.Fatalf("accept: %d %v", accepted.Status, accepted.Body)
	}
	wantError(t, s.do(http.MethodPost, "/v1/auth/sign-in", "", `{"email":"`+ownerEmail+`","password":"not the password"}`), http.StatusUnauthorized, "INVALID_CREDENTIALS")
	signedIn := s.do(http.MethodPost, "/v1/auth/sign-in", "", `{"email":"`+ownerEmail+`","password":"priya's password"}`)
	owner, _ := signedIn.Body["sessionToken"].(string)
	if signedIn.Status != http.StatusOK || owner == "" {
		t.Fatalf("sign in: %d %v", signedIn.Status, signedIn.Body)
	}
	me := s.do(http.MethodGet, "/v1/dashboard/me", owner, "")
	if me.Body["publisherId"] != targets.publisherID || me.Body["teamRole"] != "owner" {
		t.Fatalf("me: %v", me.Body)
	}
	if apps := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/apps", owner, "")); len(apps) != 2 {
		t.Fatalf("an owner's apps: %v", apps)
	}

	viewerEmail := "viewer" + stamp + "@shoply.in"
	mate := s.do(http.MethodPost, "/v1/dashboard/team/invites", owner, `{"name":"Asha","email":"`+viewerEmail+`","teamRole":"viewer"}`)
	if mate.Status != http.StatusCreated {
		t.Fatalf("invite teammate: %d %v", mate.Status, mate.Body)
	}
	mateID := mate.Body["user"].(map[string]any)["id"].(string)
	joined := s.do(http.MethodPost, "/v1/auth/accept-invite", "", `{"email":"`+viewerEmail+`","inviteCode":"`+mate.Body["inviteCode"].(string)+`","password":"asha's password"}`)
	viewer, _ := joined.Body["sessionToken"].(string)
	if joined.Status != http.StatusOK || viewer == "" {
		t.Fatalf("teammate accepts: %d %v", joined.Status, joined.Body)
	}
	if apps := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/apps", viewer, "")); len(apps) != 2 {
		t.Fatalf("a viewer reads apps: %v", apps)
	}
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/apps", viewer, `{"name":"Mine","platform":"web"}`), http.StatusForbidden, "READ_ONLY")
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/team/invites", viewer, `{"name":"X","email":"x`+stamp+`@shoply.in","teamRole":"viewer"}`), http.StatusForbidden, "READ_ONLY")
	if changed := s.do(http.MethodPost, "/v1/dashboard/me/password", viewer, `{"currentPassword":"asha's password","newPassword":"asha's new password"}`); changed.Status != http.StatusOK {
		t.Fatalf("a viewer changes their own password: %d %v", changed.Status, changed.Body)
	}

	team := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/team", owner, ""))
	if len(team) != 2 || team[1]["email"] != viewerEmail || team[1]["invited"] != false {
		t.Fatalf("team: %v", team)
	}
	if promoted := s.do(http.MethodPut, "/v1/dashboard/team/"+mateID+"/role", owner, `{"teamRole":"editor"}`); promoted.Status != http.StatusOK || promoted.Body["teamRole"] != "editor" {
		t.Fatalf("set role: %d %v", promoted.Status, promoted.Body)
	}
	ownerID := me.Body["id"].(string)
	wantError(t, s.do(http.MethodPut, "/v1/dashboard/team/"+ownerID+"/role", owner, `{"teamRole":"viewer"}`), http.StatusConflict, "LAST_OWNER")
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/team/"+ownerID+"/disable", owner, ""), http.StatusConflict, "TEAM_STATE_CONFLICT")
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/team/"+mateID+"/invite", owner, ""), http.StatusConflict, "TEAM_STATE_CONFLICT")
	if disabled := s.do(http.MethodPost, "/v1/dashboard/team/"+mateID+"/disable", owner, ""); disabled.Status != http.StatusOK || disabled.Body["disabledAt"] == nil {
		t.Fatalf("disable: %d %v", disabled.Status, disabled.Body)
	}
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/apps", viewer, ""), http.StatusUnauthorized, "INVALID_ADMIN_TOKEN")

	tokens := s.mustDashboardTokens(targets)
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/team/"+mateID+"/disable", tokens.otherPublisher, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/team", testAdminToken, ""), http.StatusForbidden, "FORBIDDEN")

	if out := s.do(http.MethodPost, "/v1/auth/sign-out", owner, ""); out.Status != http.StatusOK || out.Body["signedOut"] != true {
		t.Fatalf("sign out: %d %v", out.Status, out.Body)
	}
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/me", owner, ""), http.StatusUnauthorized, "INVALID_ADMIN_TOKEN")
}
