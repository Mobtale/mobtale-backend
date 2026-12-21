package rules

import "golang.org/x/crypto/bcrypt"

// HashPassword keeps only a bcrypt hash of the password. bcrypt reads the
// first 72 bytes.
func HashPassword(password string, cost int) (string, error) {
	hash, err := bcrypt.GenerateFromPassword(passwordBytes(password), cost)
	return string(hash), err
}
