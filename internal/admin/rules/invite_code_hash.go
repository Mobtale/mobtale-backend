package rules

// InviteCodeHash hashes a code as typed or as issued the same way. Codes are
// random, so a plain hash is enough.
func InviteCodeHash(code string) string {
	return HashToken(NormalizeInviteCode(code))
}
