package rules

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

// ParseDeliveryToken splits a deliveryId into the delivery's id and the
// signature to check. Anything malformed is ErrDeliveryInvalid.
func ParseDeliveryToken(token string) (id string, mac []byte, err error) {
	id, encodedMAC, found := strings.Cut(token, deliveryTokenSeparator)
	if !found || !isDeliveryID(id) {
		return "", nil, models.ErrDeliveryInvalid
	}
	mac, err = base64.RawURLEncoding.DecodeString(encodedMAC)
	if err != nil || len(mac) != sha256.Size {
		return "", nil, models.ErrDeliveryInvalid
	}
	return id, mac, nil
}

func isDeliveryID(id string) bool {
	random, found := strings.CutPrefix(id, models.IDPrefixDelivery)
	if !found || len(random) != hex.EncodedLen(idRandomBytes) {
		return false
	}
	_, err := hex.DecodeString(random)
	return err == nil
}
