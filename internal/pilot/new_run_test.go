package pilot

import "testing"

func TestNewRunGivesThePretendUserARunScopedRef(t *testing.T) {
	run, _ := newTestRun(t)
	if run.partnerUserRef != "pilot-user-"+testRunID || run.runID != testRunID || run.adminToken != testAdminToken {
		t.Fatalf("run %+v", run)
	}
}
