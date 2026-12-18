package rules

import (
	"slices"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

func HasRole(actor models.Actor, allowed []string) bool {
	return slices.Contains(allowed, actor.Role)
}
