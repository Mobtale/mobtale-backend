package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestCheckPlacementsAcceptGigType(t *testing.T) {
	known := map[string][]string{
		"plc_poll":  {models.GigTypeVideoPoll},
		"plc_other": {"app_install"},
		"plc_both":  {"app_install", models.GigTypeVideoPoll},
	}
	cases := []struct {
		name string
		ids  []string
		want error
	}{
		{"all accept", []string{"plc_poll", "plc_both"}, nil},
		{"one does not accept", []string{"plc_poll", "plc_other"}, models.ErrPlacementGigType},
		{"one is unknown", []string{"plc_poll", "plc_missing"}, models.ErrPlacementNotFound},
	}
	for _, tc := range cases {
		err := rules.CheckPlacementsAcceptGigType(tc.ids, known, models.GigTypeVideoPoll)
		if tc.want == nil && err != nil {
			t.Errorf("%s: %v", tc.name, err)
		}
		if tc.want != nil {
			wantErr(t, tc.name, err, tc.want)
		}
	}
}
