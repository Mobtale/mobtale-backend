package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"
	"github.com/Mobtale/mobtale-backend/internal/partnerconfig/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
)

type recordingDeprecations struct {
	got  []models.Deprecation
	fail error
}

func (r *recordingDeprecations) SDKDeprecated(_ context.Context, d models.Deprecation) error {
	r.got = append(r.got, d)
	return r.fail
}

func deprecationSettings() models.Settings {
	s := testSettings
	s.DeprecatedBelow = &sdkclient.Version{Major: 1, Minor: 4}
	return s
}

func TestNoteSDKTellsThePublisherAboutAnOldSDK(t *testing.T) {
	notes := &recordingDeprecations{}
	configs := services.NewPartnerConfigs(fakePlacements{}, fakeBlockedBrands{}, notes, deprecationSettings())
	old := models.Requester{PublisherID: "pub_1", AppID: "app_1", Environment: "live", SDKVersion: sdkclient.Version{Major: 1, Minor: 3}, Platform: "android"}
	if err := configs.NoteSDK(context.Background(), old); err != nil {
		t.Fatal(err)
	}
	want := models.Deprecation{PublisherID: "pub_1", AppID: "app_1", Environment: "live", Platform: "android", SDKVersion: "1.3.0", DeprecatedBelow: "1.4.0", MinSDKVersion: "1.2.0"}
	if len(notes.got) != 1 || notes.got[0] != want {
		t.Fatalf("got %+v, want one %+v", notes.got, want)
	}
}

func TestNoteSDKSkipsCurrentSDKsAndAnOffNotice(t *testing.T) {
	current := models.Requester{PublisherID: "pub_1", AppID: "app_1", SDKVersion: sdkclient.Version{Major: 1, Minor: 4}}
	notes := &recordingDeprecations{}
	if err := services.NewPartnerConfigs(fakePlacements{}, fakeBlockedBrands{}, notes, deprecationSettings()).NoteSDK(context.Background(), current); err != nil {
		t.Fatal(err)
	}
	old := current
	old.SDKVersion = sdkclient.Version{Major: 1}
	if err := services.NewPartnerConfigs(fakePlacements{}, fakeBlockedBrands{}, notes, testSettings).NoteSDK(context.Background(), old); err != nil {
		t.Fatal(err)
	}
	if err := services.NewPartnerConfigs(fakePlacements{}, fakeBlockedBrands{}, nil, deprecationSettings()).NoteSDK(context.Background(), old); err != nil {
		t.Fatal(err)
	}
	if len(notes.got) != 0 {
		t.Fatalf("got %+v, want no notices", notes.got)
	}
}

func TestNoteSDKReturnsTheNotifiersError(t *testing.T) {
	failure := errors.New("outbox down")
	notes := &recordingDeprecations{fail: failure}
	old := models.Requester{SDKVersion: sdkclient.Version{Major: 1}}
	if err := services.NewPartnerConfigs(fakePlacements{}, fakeBlockedBrands{}, notes, deprecationSettings()).NoteSDK(context.Background(), old); !errors.Is(err, failure) {
		t.Fatalf("got %v, want %v", err, failure)
	}
}
