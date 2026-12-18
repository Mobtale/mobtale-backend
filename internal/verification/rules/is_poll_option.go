package rules

import "slices"

func IsPollOption(optionID string, optionIDs []string) bool {
	return optionID != "" && slices.Contains(optionIDs, optionID)
}
