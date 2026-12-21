package rules

import "github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"

// Open reverses Seal. A wrong key, label or a changed byte all read as
// ErrUnreadable.
func Open(key, sealed []byte, label string) (string, error) {
	aead, err := newAEAD(key)
	if err != nil {
		return "", err
	}
	if len(sealed) < aead.NonceSize() {
		return "", models.ErrUnreadable
	}
	nonce, body := sealed[:aead.NonceSize()], sealed[aead.NonceSize():]
	plain, err := aead.Open(nil, nonce, body, []byte(label))
	if err != nil {
		return "", models.ErrUnreadable
	}
	return string(plain), nil
}
