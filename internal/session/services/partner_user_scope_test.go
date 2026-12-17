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

func TestPartnerUserScopeNamesThePublisherAndEnvironment(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	partner := mustPartner(t, pool, tenancymodels.EnvironmentSandbox)
	sessions := services.NewSessions(pool, testSettings(15*time.Minute))
	if _, err := sessions.CreateSession(ctx, partner, "user-scope-1"); err != nil {
		t.Fatal(err)
	}
	id, _, err := sessions.FindPartnerUserID(ctx, partner, "user-scope-1")
	if err != nil {
		t.Fatal(err)
	}
	want := models.PartnerUserScope{PublisherID: partner.PublisherID, Environment: tenancymodels.EnvironmentSandbox}
	if got, err := sessions.PartnerUserScope(ctx, id); err != nil || got != want {
		t.Fatalf("got %+v, %v, want %+v", got, err, want)
	}
	if _, err := sessions.PartnerUserScope(ctx, "pu_missing"); !errors.Is(err, models.ErrPartnerUserNotFound) {
		t.Fatalf("unknown user: %v", err)
	}
}
