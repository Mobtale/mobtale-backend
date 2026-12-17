package rules

import (
	"slices"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

// gigTypesByPlacement holds what each known placement accepts; a missing id
// means the placement does not exist.
func CheckPlacementsAcceptGigType(placementIDs []string, gigTypesByPlacement map[string][]string, gigType string) error {
	for _, id := range placementIDs {
		accepted, known := gigTypesByPlacement[id]
		if !known {
			return models.ErrPlacementNotFound
		}
		if !slices.Contains(accepted, gigType) {
			return models.ErrPlacementGigType
		}
	}
	return nil
}
