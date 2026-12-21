package routes

import (
	"context"

	adminhandlers "github.com/Mobtale/mobtale-backend/internal/admin/handlers"
	adminrules "github.com/Mobtale/mobtale-backend/internal/admin/rules"
	payoutprofilemodels "github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
)

// Hands payout details the publisher user admin authenticated, and whether
// they own its team.
func payoutEditorFrom(ctx context.Context) (payoutprofilemodels.Editor, bool) {
	actor, ok := adminhandlers.ActorFrom(ctx)
	if !ok {
		return payoutprofilemodels.Editor{}, false
	}
	publisherID, ok := dashboardPublisherOf(actor)
	if !ok {
		return payoutprofilemodels.Editor{}, false
	}
	return payoutprofilemodels.Editor{
		PublisherID: publisherID, UserID: actor.ID, UserName: actor.Name, Owner: adminrules.IsTeamOwner(actor),
	}, true
}
