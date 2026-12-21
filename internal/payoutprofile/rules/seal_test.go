package rules

import (
	"bytes"
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
)

var testKey = []byte("rules-test-payout-key-32-bytes!!")

func TestSealOpensOnlyWithTheSameKeyAndLabel(t *testing.T) {
	label := SealLabel("pub_1", FieldAccountNumber)
	sealed, err := Seal(testKey, "000123456789", label)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, []byte("000123456789")) {
		t.Fatal("the number shows in the sealed value")
	}
	again, _ := Seal(testKey, "000123456789", label)
	if bytes.Equal(sealed, again) {
		t.Fatal("two seals of one number match, so the nonce is reused")
	}
	if plain, err := Open(testKey, sealed, label); err != nil || plain != "000123456789" {
		t.Fatalf("open: %q, %v", plain, err)
	}
	otherKey := bytes.Repeat([]byte{7}, 32)
	tampered := append([]byte{}, sealed...)
	tampered[len(tampered)-1] ^= 1
	for name, try := range map[string]func() (string, error){
		"other key":       func() (string, error) { return Open(otherKey, sealed, label) },
		"other publisher": func() (string, error) { return Open(testKey, sealed, SealLabel("pub_2", FieldAccountNumber)) },
		"other field":     func() (string, error) { return Open(testKey, sealed, SealLabel("pub_1", FieldPAN)) },
		"changed byte":    func() (string, error) { return Open(testKey, tampered, label) },
		"too short":       func() (string, error) { return Open(testKey, sealed[:5], label) },
	} {
		if _, err := try(); !errors.Is(err, models.ErrUnreadable) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := Seal([]byte("short"), "x", label); err == nil {
		t.Fatal("a short key sealed")
	}
}
