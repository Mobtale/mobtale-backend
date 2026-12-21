package rules_test

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

func TestNormalizeEmail(t *testing.T) {
	if got, err := rules.NormalizeEmail("  Priya@Shoply.IN "); err != nil || got != "priya@shoply.in" {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, bad := range []string{"", "priya", "@shoply.in", "priya@", "priya@shoply", "pri ya@shoply.in", "a@b@c.in", "a@.in", "a@in.", strings.Repeat("a", 250) + "@b.in"} {
		if _, err := rules.NormalizeEmail(bad); !errors.Is(err, models.ErrInvalidEmail) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func TestPasswordsHashAndMatch(t *testing.T) {
	if err := rules.CheckPassword("short"); !errors.Is(err, models.ErrInvalidPassword) {
		t.Fatalf("short password: %v", err)
	}
	if err := rules.CheckPassword(strings.Repeat("x", 129)); !errors.Is(err, models.ErrInvalidPassword) {
		t.Fatalf("long password: %v", err)
	}
	long := strings.Repeat("é", 128)
	hash, err := rules.HashPassword(long, bcrypt.MinCost)
	if err != nil || !rules.PasswordMatches(hash, long) {
		t.Fatalf("a password over bcrypt's 72 bytes: %v", err)
	}
	hash, err = rules.HashPassword("correct horse battery", bcrypt.MinCost)
	if err != nil || strings.Contains(hash, "correct") {
		t.Fatalf("hash: %q, %v", hash, err)
	}
	if !rules.PasswordMatches(hash, "correct horse battery") || rules.PasswordMatches(hash, "wrong horse battery") || rules.PasswordMatches("", "anything at all") {
		t.Fatal("password matching")
	}
}

func TestInviteCodes(t *testing.T) {
	code := rules.NewInviteCode()
	if !regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}$`).MatchString(code) {
		t.Fatalf("code %q", code)
	}
	if rules.NewInviteCode() == code {
		t.Fatal("two codes alike")
	}
	if got := rules.NormalizeInviteCode(" 7kq2-m9xa 4ht1 "); got != "7KQ2M9XA4HT1" {
		t.Fatalf("normalized %q", got)
	}
	if rules.NormalizeInviteCode(code) != strings.ReplaceAll(code, "-", "") {
		t.Fatal("an issued code normalizes to itself without dashes")
	}
}

func TestTeamRolesAndChanges(t *testing.T) {
	for _, role := range []string{"owner", "editor", "viewer"} {
		if !rules.IsTeamRole(role) {
			t.Errorf("%s", role)
		}
	}
	if rules.IsTeamRole("admin") {
		t.Fatal("admin is no team role")
	}
	if rules.MayChange(models.Actor{TeamRole: models.TeamViewer}) || !rules.MayChange(models.Actor{TeamRole: models.TeamEditor}) || !rules.MayChange(models.Actor{}) {
		t.Fatal("may change")
	}
	if !strings.HasPrefix(rules.NewSessionToken(), "mds_") {
		t.Fatal("session token prefix")
	}
}
