package rules

import "testing"

func TestPerUnitPaise(t *testing.T) {
	cases := []struct {
		total, units, per, want int64
		ok                      bool
	}{
		{1000, 4, 1, 250, true},
		{1001, 2, 1, 501, true},
		{1000, 3, 1, 333, true},
		{250, 1, 1000, 250000, true},
		{2500, 3000, 1000, 833, true},
		{500, 0, 1, 0, false},
	}
	for _, c := range cases {
		got, ok := PerUnitPaise(c.total, c.units, c.per)
		if got != c.want || ok != c.ok {
			t.Errorf("PerUnitPaise(%d, %d, %d) = %d, %v; want %d, %v", c.total, c.units, c.per, got, ok, c.want, c.ok)
		}
	}
}
