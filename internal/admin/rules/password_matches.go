package rules

import "golang.org/x/crypto/bcrypt"

// unknownAccountHash is a cost-12 hash of random text nobody kept. It is
// checked when there is no account, so a wrong email takes about as long as a
// wrong password at the production cost.
const unknownAccountHash = "$2a$12$mTAJJ3Qga46LajKX9y9ck.JQgVxSgIk43tc2lOIbcjgZXH94JYRB2"

// PasswordMatches compares in constant time; an empty hash never matches.
func PasswordMatches(hash, password string) bool {
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword([]byte(unknownAccountHash), passwordBytes(password))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), passwordBytes(password)) == nil
}
