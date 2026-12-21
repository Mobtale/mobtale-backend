package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// Invite adds a user who sets a password with the returned code, the only
// copy of it. With no team role, and always for a super admin, it is an owner.
func (a *Admin) Invite(ctx context.Context, in models.NewInvite, now time.Time) (models.IssuedInvite, error) {
	scoped, err := rules.ValidateNewUser(models.NewDashboardUser{Name: in.Name, Role: in.Role, BrandID: in.BrandID, PublisherID: in.PublisherID})
	if err != nil {
		return models.IssuedInvite{}, err
	}
	email, err := rules.NormalizeEmail(in.Email)
	if err != nil {
		return models.IssuedInvite{}, err
	}
	teamRole := in.TeamRole
	if teamRole == "" || scoped.Role == models.RoleSuperAdmin {
		teamRole = models.TeamOwner
	}
	if !rules.IsTeamRole(teamRole) {
		return models.IssuedInvite{}, models.ErrInvalidTeamRole
	}
	at := now.UTC().Truncate(time.Microsecond)
	u := models.DashboardUser{
		ID: rules.NewID(models.IDPrefixDashboardUser), Name: scoped.Name, Role: scoped.Role,
		BrandID: scoped.BrandID, PublisherID: scoped.PublisherID, Email: email, TeamRole: teamRole, Invited: true, CreatedAt: at,
	}
	code, expiresAt := rules.NewInviteCode(), at.Add(a.settings.InviteTTL)
	if err := repository.InsertInvitedUser(ctx, a.pool, u, rules.InviteCodeHash(code), expiresAt, in.InvitedBy); err != nil {
		if errors.Is(err, models.ErrEmailTaken) || errors.Is(err, models.ErrBrandNotFound) || errors.Is(err, models.ErrPublisherNotFound) {
			return models.IssuedInvite{}, err
		}
		return models.IssuedInvite{}, fmt.Errorf("insert invited user: %w", err)
	}
	return models.IssuedInvite{User: u, Code: code, ExpiresAt: expiresAt}, nil
}
