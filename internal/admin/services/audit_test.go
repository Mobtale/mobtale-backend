package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

func TestAuditEntryIsWrittenBeforeAndFinishedAfter(t *testing.T) {
	admin, _ := newTestAdmin(t)
	ctx := context.Background()
	actorID := "dsh_audit_" + time.Now().Format("150405.000000000")
	id, err := admin.BeginAudit(ctx, models.AuditStart{
		ActorID: actorID, Method: "POST", Pattern: "POST /v1/admin/campaigns/{campaignId}/approve", RequestID: "req_1",
		PathValue: func(name string) string { return map[string]string{"campaignId": "cmp_1"}[name] },
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	page, err := admin.AuditLog(ctx, models.AuditFilter{ActorID: actorID})
	if err != nil || len(page.Entries) != 1 {
		t.Fatalf("got %+v, %v", page, err)
	}
	if e := page.Entries[0]; e.ID != id || e.Status != nil || e.FinishedAt != nil || e.Target["campaignId"] != "cmp_1" || e.RequestID != "req_1" ||
		e.Route != "/v1/admin/campaigns/{campaignId}/approve" || e.Method != "POST" {
		t.Fatalf("pending entry %+v", e)
	}

	if err := admin.FinishAudit(ctx, id, 200, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := admin.FinishAudit(ctx, id, 500, time.Now()); err != nil {
		t.Fatal(err)
	}
	page, err = admin.AuditLog(ctx, models.AuditFilter{ActorID: actorID})
	if err != nil || page.Entries[0].Status == nil || *page.Entries[0].Status != 200 || page.Entries[0].FinishedAt == nil {
		t.Fatalf("finished entry must keep its first status: %+v, %v", page, err)
	}
}

func TestAuditLogPagesNewestFirst(t *testing.T) {
	admin, _ := newTestAdmin(t)
	ctx := context.Background()
	actorID := "dsh_page_" + time.Now().Format("150405.000000000")
	var ids []int64
	for range 5 {
		id, err := admin.BeginAudit(ctx, models.AuditStart{ActorID: actorID, Method: "POST", Pattern: "POST /v1/admin/brands", RequestID: "req"}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	var got []int64
	before := int64(0)
	for {
		page, err := admin.AuditLog(ctx, models.AuditFilter{ActorID: actorID, Before: before})
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range page.Entries {
			got = append(got, e.ID)
		}
		if page.NextBefore == 0 {
			break
		}
		before = page.NextBefore
	}
	if len(got) != 5 {
		t.Fatalf("got %v", got)
	}
	for i := range got {
		if got[i] != ids[len(ids)-1-i] {
			t.Fatalf("got %v, want newest first of %v", got, ids)
		}
	}
	if _, err := admin.AuditLog(ctx, models.AuditFilter{Before: -1}); !errors.Is(err, models.ErrInvalidAuditCursor) {
		t.Fatalf("negative cursor: %v", err)
	}
}
