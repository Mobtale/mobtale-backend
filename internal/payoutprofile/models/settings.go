package models

// Settings hold the 32-byte AES-256 key that seals the numbers, under
// KeyVersion.
type Settings struct {
	Key        []byte
	KeyVersion int16
}
