package pilot

import (
	"encoding/hex"
	"testing"
)

func TestNewRunIDIsRandomHex(t *testing.T) {
	a, errA := NewRunID()
	b, errB := NewRunID()
	if errA != nil || errB != nil || a == b || len(a) != 2*runIDBytes {
		t.Fatalf("ids %q and %q, errors %v %v", a, b, errA, errB)
	}
	if _, err := hex.DecodeString(a); err != nil {
		t.Fatalf("%q is not hex", a)
	}
}
