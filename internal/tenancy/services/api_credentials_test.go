package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestIssuedSecretAuthenticatesAsItsApp(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	app := mustApp(t, tenancy)

	issued, err := tenancy.IssueAPICredential(ctx, app.ID, models.EnvironmentSandbox)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(issued.Secret, issued.Credential.SecretPrefix) || issued.Credential.RevokedAt != nil {
		t.Fatalf("issued = %+v", issued.Credential)
	}

	partner, err := tenancy.AuthenticatePartner(ctx, issued.Secret)
	if err != nil {
		t.Fatal(err)
	}
	want := models.PartnerIdentity{PublisherID: app.PublisherID, AppID: app.ID, Environment: models.EnvironmentSandbox, CredentialID: issued.Credential.ID}
	if partner != want {
		t.Fatalf("partner = %+v, want %+v", partner, want)
	}
}

func TestOnlyAHashOfTheSecretIsStored(t *testing.T) {
	tenancy, pool := newTestTenancy(t)
	ctx := context.Background()
	issued, err := tenancy.IssueAPICredential(ctx, mustApp(t, tenancy).ID, models.EnvironmentLive)
	if err != nil {
		t.Fatal(err)
	}
	var found int
	err = pool.QueryRow(ctx, `SELECT count(*) FROM api_credentials WHERE id = $1 AND (secret_hash = $2 OR secret_prefix = $2)`, issued.Credential.ID, issued.Secret).Scan(&found)
	if err != nil || found != 0 {
		t.Fatalf("plaintext secret found in database (count %d, err %v)", found, err)
	}
}

func TestUnknownOrRevokedSecretIsRejected(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	issued, err := tenancy.IssueAPICredential(ctx, mustApp(t, tenancy).ID, models.EnvironmentLive)
	if err != nil {
		t.Fatal(err)
	}

	for _, secret := range []string{"", "mts_live_unknown", issued.Secret + "x"} {
		if _, err := tenancy.AuthenticatePartner(ctx, secret); !errors.Is(err, models.ErrInvalidSecret) {
			t.Errorf("secret %q: got %v", secret, err)
		}
	}

	first, err := tenancy.RevokeAPICredential(ctx, issued.Credential.ID)
	if err != nil || first.RevokedAt == nil {
		t.Fatalf("revoke = %+v, %v", first, err)
	}
	if _, err := tenancy.AuthenticatePartner(ctx, issued.Secret); !errors.Is(err, models.ErrInvalidSecret) {
		t.Fatalf("revoked secret still authenticates: %v", err)
	}

	second, err := tenancy.RevokeAPICredential(ctx, issued.Credential.ID)
	if err != nil || !second.RevokedAt.Equal(*first.RevokedAt) {
		t.Fatalf("second revoke changed revokedAt: %v vs %v, %v", second.RevokedAt, first.RevokedAt, err)
	}

	if _, err := tenancy.RevokeAPICredential(ctx, "key_missing"); !errors.Is(err, models.ErrCredentialNotFound) {
		t.Errorf("revoke missing: %v", err)
	}
}

func TestRevokingOneSecretLeavesOthersWorking(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	app := mustApp(t, tenancy)
	old, _ := tenancy.IssueAPICredential(ctx, app.ID, models.EnvironmentLive)
	rotated, _ := tenancy.IssueAPICredential(ctx, app.ID, models.EnvironmentLive)

	if _, err := tenancy.RevokeAPICredential(ctx, old.Credential.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := tenancy.AuthenticatePartner(ctx, rotated.Secret); err != nil {
		t.Fatalf("rotated secret stopped working: %v", err)
	}
}
