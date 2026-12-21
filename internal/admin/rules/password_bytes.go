package rules

const bcryptMaxBytes = 72

// passwordBytes cuts a password to what bcrypt reads, since bcrypt refuses longer input.
func passwordBytes(password string) []byte {
	b := []byte(password)
	if len(b) > bcryptMaxBytes {
		return b[:bcryptMaxBytes]
	}
	return b
}
