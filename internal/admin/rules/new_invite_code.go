package rules

import (
	"crypto/rand"
	"strings"
)

// Crockford's base32 letters: no I, L, O or U, so a typed code is hard to get wrong.
const inviteAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

const inviteCodeLength = 12

// NewInviteCode is 12 random characters in groups of four, about 60 bits,
// such as 7KQ2-M9XA-4HT1. Ten wrong tries lock the account.
func NewInviteCode() string {
	b := make([]byte, inviteCodeLength)
	_, _ = rand.Read(b)
	var code strings.Builder
	for i, v := range b {
		if i > 0 && i%4 == 0 {
			code.WriteByte('-')
		}
		code.WriteByte(inviteAlphabet[int(v)%len(inviteAlphabet)])
	}
	return code.String()
}
