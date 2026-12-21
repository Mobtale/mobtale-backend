package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

func uniqueEmail(prefix string) string {
	return prefix + "+" + strings.TrimPrefix(models.IDPrefixDashboardUser, "dsh") + time.Now().Format("150405.000000000") + "@shoply.in"
}

func TestAnInviteSetsAPasswordAndSignsIn(t *testing.T) {
	admin, pool := newTestAdmin(t)
	ctx := context.Background()
	now := time.Now()
	publisherID := newTenant(t, pool, "publishers", "pub_sgn_")
	email := uniqueEmail("priya")
	invite, err := admin.Invite(ctx, models.NewInvite{Name: "Priya", Email: " " + strings.ToUpper(email) + " ", Role: models.RolePublisher, PublisherID: publisherID, TeamRole: models.TeamOwner, InvitedBy: "bootstrap"}, now)
	if err != nil || invite.Code == "" || invite.User.Email != email || !invite.User.Invited || !invite.ExpiresAt.After(now) {
		t.Fatalf("invite: %+v, %v", invite, err)
	}
	if _, err := admin.Invite(ctx, models.NewInvite{Name: "Again", Email: email, Role: models.RolePublisher, PublisherID: publisherID, TeamRole: models.TeamViewer}, now); !errors.Is(err, models.ErrEmailTaken) {
		t.Fatalf("a second invite to the same email: %v", err)
	}
	if _, err := admin.SignIn(ctx, email, "anything at all", now); !errors.Is(err, models.ErrInvalidCredentials) {
		t.Fatalf("sign in before setting a password: %v", err)
	}
	if _, err := admin.AcceptInvite(ctx, email, invite.Code, "short", now); !errors.Is(err, models.ErrInvalidPassword) {
		t.Fatalf("short password: %v", err)
	}
	if _, err := admin.AcceptInvite(ctx, email, "AAAA-BBBB-CCCC", "a long enough password", now); !errors.Is(err, models.ErrInvalidInvite) {
		t.Fatalf("wrong code: %v", err)
	}
	session, err := admin.AcceptInvite(ctx, email, strings.ToLower(strings.ReplaceAll(invite.Code, "-", " ")), "a long enough password", now)
	if err != nil || !strings.HasPrefix(session.Token, models.SessionTokenPrefix) || session.Actor.PublisherID != publisherID || session.Actor.TeamRole != models.TeamOwner {
		t.Fatalf("accept: %+v, %v", session, err)
	}
	if _, err := admin.AcceptInvite(ctx, email, invite.Code, "another long password", now); !errors.Is(err, models.ErrInvalidInvite) {
		t.Fatalf("a used code works again: %v", err)
	}
	actor, err := admin.Authenticate(ctx, session.Token)
	if err != nil || actor.ID != invite.User.ID {
		t.Fatalf("session: %+v, %v", actor, err)
	}

	again, err := admin.SignIn(ctx, strings.ToUpper(email), "a long enough password", time.Now())
	if err != nil || again.Token == session.Token {
		t.Fatalf("sign in: %+v, %v", again, err)
	}
	if err := admin.SignOut(ctx, again.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Authenticate(ctx, again.Token); !errors.Is(err, models.ErrInvalidToken) {
		t.Fatalf("a signed-out session still works: %v", err)
	}

	if err := admin.ChangePassword(ctx, actor, session.Token, "wrong current one", "a brand new password", now); !errors.Is(err, models.ErrWrongPassword) {
		t.Fatalf("wrong current password: %v", err)
	}
	other, _ := admin.SignIn(ctx, email, "a long enough password", time.Now())
	if err := admin.ChangePassword(ctx, actor, session.Token, "a long enough password", "a brand new password", now); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Authenticate(ctx, other.Token); !errors.Is(err, models.ErrInvalidToken) {
		t.Fatalf("another session survived a password change: %v", err)
	}
	if _, err := admin.Authenticate(ctx, session.Token); err != nil {
		t.Fatalf("the session that changed the password ended: %v", err)
	}
	if _, err := admin.SignIn(ctx, email, "a long enough password", time.Now()); !errors.Is(err, models.ErrInvalidCredentials) {
		t.Fatalf("the old password still works: %v", err)
	}
}

func TestWrongPasswordsLockTheAccount(t *testing.T) {
	admin, pool := newTestAdmin(t)
	ctx := context.Background()
	now := time.Now()
	brandID := newTenant(t, pool, "brands", "brd_sgn_")
	email := uniqueEmail("ravi")
	invite, err := admin.Invite(ctx, models.NewInvite{Name: "Ravi", Email: email, Role: models.RoleBrand, BrandID: brandID, TeamRole: models.TeamEditor}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.AcceptInvite(ctx, email, invite.Code, "the right password", now); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if _, err := admin.SignIn(ctx, email, "the wrong password", now); !errors.Is(err, models.ErrInvalidCredentials) {
			t.Fatalf("wrong password: %v", err)
		}
	}
	if _, err := admin.SignIn(ctx, email, "the right password", now); !errors.Is(err, models.ErrInvalidCredentials) {
		t.Fatalf("a locked account signed in: %v", err)
	}
	if s, err := admin.SignIn(ctx, email, "the right password", now.Add(2*time.Minute)); err != nil || s.Actor.TeamRole != models.TeamEditor {
		t.Fatalf("after the lockout: %+v, %v", s, err)
	}
	if _, err := admin.SignIn(ctx, "nobody@shoply.in", "the right password", now); !errors.Is(err, models.ErrInvalidCredentials) {
		t.Fatalf("unknown email: %v", err)
	}
	if _, err := admin.SignIn(ctx, "not an email", "the right password", now); !errors.Is(err, models.ErrInvalidCredentials) {
		t.Fatalf("malformed email: %v", err)
	}
}

func TestOwnersManageTheirTeam(t *testing.T) {
	admin, pool := newTestAdmin(t)
	ctx := context.Background()
	now := time.Now()
	publisherID := newTenant(t, pool, "publishers", "pub_team_")
	otherID := newTenant(t, pool, "publishers", "pub_team_")
	ownerInvite, err := admin.Invite(ctx, models.NewInvite{Name: "Owner", Email: uniqueEmail("owner"), Role: models.RolePublisher, PublisherID: publisherID, TeamRole: models.TeamOwner}, now)
	if err != nil {
		t.Fatal(err)
	}
	owner := models.Actor{ID: ownerInvite.User.ID, Role: models.RolePublisher, PublisherID: publisherID, TeamRole: models.TeamOwner}
	stranger := models.Actor{ID: "dsh_x", Role: models.RolePublisher, PublisherID: otherID, TeamRole: models.TeamOwner}
	editor := models.Actor{ID: "dsh_e", Role: models.RolePublisher, PublisherID: publisherID, TeamRole: models.TeamEditor}

	mate, err := admin.InviteTeammate(ctx, owner, "Asha", uniqueEmail("asha"), models.TeamViewer, now)
	if err != nil || mate.User.PublisherID != publisherID || mate.User.TeamRole != models.TeamViewer {
		t.Fatalf("invite teammate: %+v, %v", mate, err)
	}
	if _, err := admin.InviteTeammate(ctx, editor, "Nope", uniqueEmail("nope"), models.TeamViewer, now); !errors.Is(err, models.ErrNotTeamOwner) {
		t.Fatalf("an editor invites: %v", err)
	}
	if _, err := admin.InviteTeammate(ctx, owner, "Nope", uniqueEmail("nope"), "admin", now); !errors.Is(err, models.ErrInvalidTeamRole) {
		t.Fatalf("bad team role: %v", err)
	}
	team, err := admin.Team(ctx, owner)
	if err != nil || len(team) != 2 || !team[1].Invited {
		t.Fatalf("team: %+v, %v", team, err)
	}
	if theirs, _ := admin.Team(ctx, stranger); len(theirs) != 0 {
		t.Fatalf("a stranger sees %+v", theirs)
	}

	reissued, err := admin.ReinviteTeammate(ctx, owner, mate.User.ID, now)
	if err != nil || reissued.Code == mate.Code {
		t.Fatalf("reinvite: %+v, %v", reissued, err)
	}
	if _, err := admin.AcceptInvite(ctx, mate.User.Email, mate.Code, "asha's own password", now); !errors.Is(err, models.ErrInvalidInvite) {
		t.Fatalf("the replaced code still works: %v", err)
	}
	if _, err := admin.AcceptInvite(ctx, mate.User.Email, reissued.Code, "asha's own password", now); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.ReinviteTeammate(ctx, owner, mate.User.ID, now); !errors.Is(err, models.ErrNotInvited) {
		t.Fatalf("reinvite after joining: %v", err)
	}

	if promoted, err := admin.SetTeammateRole(ctx, owner, mate.User.ID, models.TeamEditor); err != nil || promoted.TeamRole != models.TeamEditor {
		t.Fatalf("set role: %+v, %v", promoted, err)
	}
	if _, err := admin.SetTeammateRole(ctx, stranger, mate.User.ID, models.TeamOwner); !errors.Is(err, models.ErrUserNotFound) {
		t.Fatalf("a stranger sets a role: %v", err)
	}
	if _, err := admin.SetTeammateRole(ctx, owner, owner.ID, models.TeamViewer); !errors.Is(err, models.ErrLastOwner) {
		t.Fatalf("the last owner stepped down: %v", err)
	}
	if _, err := admin.DisableTeammate(ctx, owner, owner.ID, now); !errors.Is(err, models.ErrOwnAccount) {
		t.Fatalf("an owner disabled themselves: %v", err)
	}
	session, err := admin.SignIn(ctx, mate.User.Email, "asha's own password", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if disabled, err := admin.DisableTeammate(ctx, owner, mate.User.ID, now); err != nil || disabled.DisabledAt == nil {
		t.Fatalf("disable: %+v, %v", disabled, err)
	}
	if _, err := admin.Authenticate(ctx, session.Token); !errors.Is(err, models.ErrInvalidToken) {
		t.Fatalf("a disabled teammate's session still works: %v", err)
	}
	if _, err := admin.SignIn(ctx, mate.User.Email, "asha's own password", time.Now()); !errors.Is(err, models.ErrInvalidCredentials) {
		t.Fatalf("a disabled teammate signs in: %v", err)
	}
}

func TestViewersOnlyRead(t *testing.T) {
	admin, pool := newTestAdmin(t)
	ctx := context.Background()
	brandID := newTenant(t, pool, "brands", "brd_view_")
	email := uniqueEmail("viewer")
	invite, err := admin.Invite(ctx, models.NewInvite{Name: "Viewer", Email: email, Role: models.RoleBrand, BrandID: brandID, TeamRole: models.TeamViewer}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	session, err := admin.AcceptInvite(ctx, email, invite.Code, "viewer password 1", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Authorize(ctx, session.Token, []string{models.RoleBrand}, false); err != nil {
		t.Fatalf("a viewer reads: %v", err)
	}
	if _, err := admin.Authorize(ctx, session.Token, []string{models.RoleBrand}, true); !errors.Is(err, models.ErrReadOnly) {
		t.Fatalf("a viewer changes: %v", err)
	}
}

func TestAnExpiredInviteCodeIsRefused(t *testing.T) {
	admin, pool := newTestAdmin(t)
	ctx := context.Background()
	now := time.Now()
	brandID := newTenant(t, pool, "brands", "brd_exp_")
	email := uniqueEmail("late")
	invite, err := admin.Invite(ctx, models.NewInvite{Name: "Late", Email: email, Role: models.RoleBrand, BrandID: brandID, TeamRole: models.TeamOwner}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.AcceptInvite(ctx, email, invite.Code, "a long enough password", invite.ExpiresAt); !errors.Is(err, models.ErrInvalidInvite) {
		t.Fatalf("expired code: %v", err)
	}
}
