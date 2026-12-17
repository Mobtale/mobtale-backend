package rules_test

import (
	"errors"
	"testing"
)

func wantErr(t *testing.T, name string, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Errorf("%s: err = %v, want %v", name, got, want)
	}
}
