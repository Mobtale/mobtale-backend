package rules

import (
	"encoding/base64"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

const deliveryTokenSeparator = "."

// DeliveryToken is the deliveryId the SDK sees: the delivery's id and its
// signature. It carries nothing about the user.
func DeliveryToken(key []byte, d models.Delivery) string {
	return d.ID + deliveryTokenSeparator + base64.RawURLEncoding.EncodeToString(DeliveryMAC(key, d))
}
