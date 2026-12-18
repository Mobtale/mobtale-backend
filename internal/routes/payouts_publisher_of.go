package routes

import adminmodels "github.com/Mobtale/mobtale-backend/internal/admin/models"

// payoutsPublisherOf names the publisher whose earnings a dashboard actor
// may see: only a publisher user's own.
func payoutsPublisherOf(a adminmodels.Actor) (string, bool) {
	if a.Role == adminmodels.RolePublisher && a.PublisherID != "" {
		return a.PublisherID, true
	}
	return "", false
}
