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

func TestPartnerUserRefGivesBackThePartnersRef(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	partner := mustPartner(t, pool, tenancymodels.EnvironmentLive)
	sessions := services.NewSessions(pool, testSettings(15*time.Minute))
	if _, err := sessions.CreateSession(ctx, partner, "user-ref-1"); err != nil {
		t.Fatal(err)
	}
	id, _, err := sessions.FindPartnerUserID(ctx, partner, "user-ref-1")
	if err != nil {
		t.Fatal(err)
	}
	if ref, err := sessions.PartnerUserRef(ctx, id); err != nil || ref != "user-ref-1" {
		t.Fatalf("got %q, %v", ref, err)
	}
	if _, err := sessions.PartnerUserRef(ctx, "pu_missing"); !errors.Is(err, models.ErrPartnerUserNotFound) {
		t.Fatalf("unknown user: %v", err)
	}
}
