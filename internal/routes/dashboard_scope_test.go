package routes

import (
	"context"
	"testing"

	adminmodels "github.com/Mobtale/mobtale-backend/internal/admin/models"
	campaignmodels "github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	eventmodels "github.com/Mobtale/mobtale-backend/internal/events/models"
)

var (
	superAdmin       = adminmodels.Actor{ID: "bootstrap", Role: adminmodels.RoleSuperAdmin}
	brandActor       = adminmodels.Actor{ID: "dsh_1", Role: adminmodels.RoleBrand, BrandID: "brd_1"}
	publisherActor   = adminmodels.Actor{ID: "dsh_2", Role: adminmodels.RolePublisher, PublisherID: "pub_1"}
	brandWithoutID   = adminmodels.Actor{ID: "dsh_3", Role: adminmodels.RoleBrand}
	publisherNoID    = adminmodels.Actor{ID: "dsh_4", Role: adminmodels.RolePublisher}
	unknownRoleActor = adminmodels.Actor{ID: "dsh_5", Role: "owner"}
)

func TestEventsViewerOf(t *testing.T) {
	tests := []struct {
		actor  adminmodels.Actor
		want   eventmodels.Viewer
		wantOK bool
	}{
		{superAdmin, eventmodels.Viewer{}, true},
		{brandActor, eventmodels.Viewer{BrandID: "brd_1"}, true},
		{publisherActor, eventmodels.Viewer{PublisherID: "pub_1"}, true},
		{brandWithoutID, eventmodels.Viewer{}, false},
		{publisherNoID, eventmodels.Viewer{}, false},
		{unknownRoleActor, eventmodels.Viewer{}, false},
	}
	for _, tt := range tests {
		if got, ok := eventsViewerOf(tt.actor); got != tt.want || ok != tt.wantOK {
			t.Errorf("%s: got %+v %v, want %+v %v", tt.actor.ID, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestCampaignsViewerOf(t *testing.T) {
	tests := []struct {
		actor  adminmodels.Actor
		want   campaignmodels.Viewer
		wantOK bool
	}{
		{superAdmin, campaignmodels.Viewer{}, true},
		{brandActor, campaignmodels.Viewer{BrandID: "brd_1"}, true},
		{publisherActor, campaignmodels.Viewer{}, false},
		{brandWithoutID, campaignmodels.Viewer{}, false},
		{unknownRoleActor, campaignmodels.Viewer{}, false},
	}
	for _, tt := range tests {
		if got, ok := campaignsViewerOf(tt.actor); got != tt.want || ok != tt.wantOK {
			t.Errorf("%s: got %+v %v, want %+v %v", tt.actor.ID, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestDashboardPublisherOf(t *testing.T) {
	for _, tt := range []struct {
		actor  adminmodels.Actor
		want   string
		wantOK bool
	}{
		{publisherActor, "pub_1", true},
		{superAdmin, "", false},
		{brandActor, "", false},
		{publisherNoID, "", false},
	} {
		if got, ok := dashboardPublisherOf(tt.actor); got != tt.want || ok != tt.wantOK {
			t.Errorf("%s: got %q %v, want %q %v", tt.actor.ID, got, ok, tt.want, tt.wantOK)
		}
	}
}

// Without an authenticated actor there is no scope at all.
func TestDashboardScopesNeedAnActor(t *testing.T) {
	ctx := context.Background()
	if _, ok := eventsViewerFrom(ctx); ok {
		t.Error("events viewer without an actor")
	}
	if _, ok := campaignsViewerFrom(ctx); ok {
		t.Error("campaigns viewer without an actor")
	}
	if _, ok := dashboardPublisherFrom(ctx); ok {
		t.Error("dashboard publisher without an actor")
	}
}
