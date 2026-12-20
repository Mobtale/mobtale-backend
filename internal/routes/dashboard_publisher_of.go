package routes

import adminmodels "github.com/Mobtale/mobtale-backend/internal/admin/models"

// dashboardPublisherOf names the publisher whose earnings, payouts, blocked
// brands and webhook endpoints a dashboard actor may see and change: only a
// publisher user's own.
func dashboardPublisherOf(a adminmodels.Actor) (string, bool) {
	if a.Role == adminmodels.RolePublisher && a.PublisherID != "" {
		return a.PublisherID, true
	}
	return "", false
}
