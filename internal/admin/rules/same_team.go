package rules

import "github.com/Mobtale/mobtale-backend/internal/admin/models"

// SameTeam is whether the user belongs to the actor's own brand or publisher.
func SameTeam(a models.Actor, u models.DashboardUser) bool {
	switch a.Role {
	case models.RoleBrand:
		return a.BrandID != "" && u.Role == models.RoleBrand && u.BrandID == a.BrandID
	case models.RolePublisher:
		return a.PublisherID != "" && u.Role == models.RolePublisher && u.PublisherID == a.PublisherID
	}
	return false
}
