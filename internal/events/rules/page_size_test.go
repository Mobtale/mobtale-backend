package rules

import "testing"

func TestPageSize(t *testing.T) {
	cases := []struct{ requested, want int }{{0, 20}, {5, 5}, {500, 100}}
	for _, c := range cases {
		if got := PageSize(c.requested, 20, 100); got != c.want {
			t.Errorf("PageSize(%d) = %d, want %d", c.requested, got, c.want)
		}
	}
}
