package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
	"github.com/Mobtale/mobtale-backend/internal/session/services"
	tenancymodels "github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestFindPartnerUserIDOnlyFindsUsersAlreadySent(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	partner := mustPartner(t, pool, tenancymodels.EnvironmentLive)
	sessions := services.NewSessions(pool, testSettings(15*time.Minute))

	if _, found, err := sessions.FindPartnerUserID(ctx, partner, "user-new"); err != nil || found {
		t.Fatalf("never sent: found=%v, %v", found, err)
	}
	if _, found, _ := sessions.FindPartnerUserID(ctx, partner, "user-new"); found {
		t.Fatal("looking a user up created it")
	}
	if _, err := sessions.CreateSession(ctx, partner, "user-new"); err != nil {
		t.Fatal(err)
	}
	id, found, err := sessions.FindPartnerUserID(ctx, partner, "user-new")
	if err != nil || !found || id == "" {
		t.Fatalf("after a session: %q %v %v", id, found, err)
	}

	sandbox := partner
	sandbox.Environment = tenancymodels.EnvironmentSandbox
	if _, found, _ := sessions.FindPartnerUserID(ctx, sandbox, "user-new"); found {
		t.Fatal("a live user was found in sandbox")
	}
	if _, _, err := sessions.FindPartnerUserID(ctx, partner, "someone@example.com"); !errors.Is(err, models.ErrInvalidPartnerUserRef) {
		t.Fatalf("email ref: %v", err)
	}
}
