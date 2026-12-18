package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/partnerconfig/rules"
	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
)

func TestIsDeprecated(t *testing.T) {
	line := &sdkclient.Version{Major: 1, Minor: 4}
	cases := []struct {
		name    string
		version sdkclient.Version
		below   *sdkclient.Version
		want    bool
	}{
		{"no line", sdkclient.Version{Major: 1}, nil, false},
		{"older", sdkclient.Version{Major: 1, Minor: 3, Patch: 9}, line, true},
		{"pre-release of the line", sdkclient.Version{Major: 1, Minor: 4, PreRelease: "beta.1"}, line, true},
		{"at the line", sdkclient.Version{Major: 1, Minor: 4}, line, false},
		{"newer", sdkclient.Version{Major: 2}, line, false},
	}
	for _, c := range cases {
		if got := rules.IsDeprecated(c.version, c.below); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
