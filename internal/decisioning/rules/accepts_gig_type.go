package rules

import (
	"slices"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

func AcceptsGigType(p models.Placement, gigType string) bool {
	return slices.Contains(p.GigTypes, gigType)
}
