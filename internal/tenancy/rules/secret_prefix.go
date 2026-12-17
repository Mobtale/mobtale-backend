package rules

const secretPrefixRandomChars = 6

func SecretPrefix(secret, environment string) string {
	visible := len("mts_"+environment+"_") + secretPrefixRandomChars
	if len(secret) < visible {
		return secret
	}
	return secret[:visible]
}
