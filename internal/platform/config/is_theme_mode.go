package config

// isThemeMode says whether mode is one api/openapi.yaml allows.
func isThemeMode(mode string) bool {
	switch mode {
	case "light", "dark", "system":
		return true
	}
	return false
}
