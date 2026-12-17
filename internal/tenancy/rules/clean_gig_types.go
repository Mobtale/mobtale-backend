package rules

import (
	"slices"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

var knownGigTypes = []string{models.GigTypeVideoPoll}

// Returns the gig types sorted and without duplicates.
func CleanGigTypes(gigTypes []string) ([]string, error) {
	if len(gigTypes) == 0 {
		return nil, models.ErrInvalidGigTypes
	}
	for _, gigType := range gigTypes {
		if !slices.Contains(knownGigTypes, gigType) {
			return nil, models.ErrInvalidGigTypes
		}
	}
	cleaned := slices.Clone(gigTypes)
	slices.Sort(cleaned)
	return slices.Compact(cleaned), nil
}
