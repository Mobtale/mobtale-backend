package rules

import "testing"

func TestHashSecretIsStableAndHidesSecret(t *testing.T) {
	secret := NewSecret("sandbox")
	if HashSecret(secret) != HashSecret(secret) {
		t.Fatal("hash is not stable")
	}
	if HashSecret(secret) == HashSecret(secret+"x") {
		t.Fatal("different secrets hashed the same")
	}
	if len(HashSecret(secret)) != 64 {
		t.Fatal("expected hex SHA-256")
	}
}
