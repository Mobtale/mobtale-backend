package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"
	"github.com/Mobtale/mobtale-backend/internal/partnerconfig/services"
)

type fakePlacements struct {
	byApp map[string][]models.Placement
	err   error
}

func (f fakePlacements) AppPlacements(_ context.Context, appID string) ([]models.Placement, error) {
	return f.byApp[appID], f.err
}

type fakeBlockedBrands struct {
	byPublisher map[string][]string
	err         error
}

func (f fakeBlockedBrands) BlockedBrandIDs(_ context.Context, publisherID string) ([]string, error) {
	return f.byPublisher[publisherID], f.err
}

var testSettings = models.Settings{
	CacheTTL:           5 * time.Minute,
	MinSDKVersion:      "1.2.0",
	DailyCompletionCap: 10,
	Credit:             models.Credit{Name: "Coins", ValuePaise: 100},
	Theme:              models.Theme{Mode: "dark", PrimaryColor: "#112233"},
}

func TestGetBuildsTheSessionsAppConfig(t *testing.T) {
	configs := services.NewPartnerConfigs(
		fakePlacements{byApp: map[string][]models.Placement{
			"app_1": {{ID: "plc_1", Name: "Earn tab", GigTypes: []string{"video_poll"}}},
			"app_2": {{ID: "plc_2"}},
		}},
		fakeBlockedBrands{byPublisher: map[string][]string{"pub_1": {"brd_x"}}},
		nil,
		testSettings,
	)
	got, err := configs.Get(context.Background(), models.Requester{PublisherID: "pub_1", AppID: "app_1", Environment: "live"})
	if err != nil {
		t.Fatal(err)
	}
	if got.PartnerID != "pub_1" || got.Environment != "live" || got.MinSDKVersion != "1.2.0" || got.CacheTTL != 5*time.Minute || got.DailyCompletionCap != 10 {
		t.Fatalf("got %+v", got)
	}
	if got.Credit.Name != "Coins" || got.Theme.Mode != "dark" || got.Theme.PrimaryColor != "#112233" {
		t.Fatalf("credit %+v, theme %+v", got.Credit, got.Theme)
	}
	if len(got.Placements) != 1 || got.Placements[0].ID != "plc_1" || len(got.BlockedBrandIDs) != 1 || got.BlockedBrandIDs[0] != "brd_x" {
		t.Fatalf("placements %+v, blocked %v; want only this app's placement and the publisher's block", got.Placements, got.BlockedBrandIDs)
	}
}

func TestGetGivesEmptyListsNotNil(t *testing.T) {
	configs := services.NewPartnerConfigs(fakePlacements{}, fakeBlockedBrands{}, nil, testSettings)
	got, err := configs.Get(context.Background(), models.Requester{PublisherID: "pub_1", AppID: "app_1", Environment: "sandbox"})
	if err != nil || got.Placements == nil || got.BlockedBrandIDs == nil {
		t.Fatalf("got %+v, %v; want empty lists", got, err)
	}
}

func TestGetPassesLookupErrorsOn(t *testing.T) {
	failure := errors.New("db down")
	requester := models.Requester{PublisherID: "pub_1", AppID: "app_1"}
	if _, err := services.NewPartnerConfigs(fakePlacements{err: failure}, fakeBlockedBrands{}, nil, testSettings).Get(context.Background(), requester); !errors.Is(err, failure) {
		t.Fatalf("placements failing: %v", err)
	}
	if _, err := services.NewPartnerConfigs(fakePlacements{}, fakeBlockedBrands{err: failure}, nil, testSettings).Get(context.Background(), requester); !errors.Is(err, failure) {
		t.Fatalf("blocked brands failing: %v", err)
	}
}
