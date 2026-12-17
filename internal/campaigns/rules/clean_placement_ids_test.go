package rules_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestCleanPlacementIDs(t *testing.T) {
	got, err := rules.CleanPlacementIDs([]string{"plc_b", "plc_a", "plc_b"})
	if err != nil || !slices.Equal(got, []string{"plc_a", "plc_b"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	tooMany := make([]string, 51)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("plc_%d", i)
	}
	for name, ids := range map[string][]string{"none": nil, "empty id": {"plc_a", ""}, "too many": tooMany} {
		_, err := rules.CleanPlacementIDs(ids)
		wantErr(t, name, err, models.ErrInvalidPlacements)
	}
}
