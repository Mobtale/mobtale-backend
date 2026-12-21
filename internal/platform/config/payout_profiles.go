package config

// PayoutProfiles keep publishers' bank and tax details. They are off when
// Key is empty: the routes are not served.
type PayoutProfiles struct {
	// Key is the 32-byte AES-256 key that seals account, PAN and GSTIN
	// numbers, given base64-encoded. Losing it loses every stored number;
	// changing it needs KeyVersion raised and every profile entered again.
	Key        []byte
	KeyVersion int16
}
