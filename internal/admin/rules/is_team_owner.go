package rules

import "github.com/Mobtale/mobtale-backend/internal/admin/models"

// IsTeamOwner is whether the actor owns a brand's or a publisher's team.
func IsTeamOwner(a models.Actor) bool {
	return a.TeamRole == models.TeamOwner &&
		((a.Role == models.RoleBrand && a.BrandID != "") || (a.Role == models.RolePublisher && a.PublisherID != ""))
}
