package rules

import "github.com/Mobtale/mobtale-backend/internal/admin/models"

// MayChange is whether the actor may make changes at all: a viewer only looks.
func MayChange(actor models.Actor) bool {
	return actor.TeamRole != models.TeamViewer
}
