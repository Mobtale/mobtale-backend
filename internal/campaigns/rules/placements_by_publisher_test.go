package rules_test

import (
	"reflect"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestPlacementsByPublisher(t *testing.T) {
	got := rules.PlacementsByPublisher(
		[]string{"plc_c", "plc_a", "plc_b", "plc_gone"},
		map[string]string{"plc_a": "pub_1", "plc_b": "pub_2", "plc_c": "pub_1"},
	)
	want := map[string][]string{"pub_1": {"plc_a", "plc_c"}, "pub_2": {"plc_b"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := rules.PlacementsByPublisher(nil, nil); len(got) != 0 {
		t.Errorf("no placements: got %v", got)
	}
}
