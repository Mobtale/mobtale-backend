package rules

import "github.com/Mobtale/mobtale-backend/internal/admin/models"

func ActorOf(u models.DashboardUser) models.Actor {
	return models.Actor{ID: u.ID, Name: u.Name, Role: u.Role, BrandID: u.BrandID, PublisherID: u.PublisherID, TeamRole: u.TeamRole}
}
