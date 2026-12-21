package services

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// InviteTeammate is an owner inviting someone to their own brand or publisher.
func (a *Admin) InviteTeammate(ctx context.Context, owner models.Actor, name, email, teamRole string, now time.Time) (models.IssuedInvite, error) {
	if !rules.IsTeamOwner(owner) {
		return models.IssuedInvite{}, models.ErrNotTeamOwner
	}
	return a.Invite(ctx, models.NewInvite{
		Name: name, Email: email, Role: owner.Role, BrandID: owner.BrandID, PublisherID: owner.PublisherID,
		TeamRole: teamRole, InvitedBy: owner.ID,
	}, now)
}
