package routes

import (
	adminmodels "github.com/Mobtale/mobtale-backend/internal/admin/models"
	eventmodels "github.com/Mobtale/mobtale-backend/internal/events/models"
)

// eventsViewerOf turns a dashboard actor into the scope of the event reports
// it may read. A brand or publisher actor with no id of its own gets no
// scope at all, so a broken user can never read everything.
func eventsViewerOf(a adminmodels.Actor) (eventmodels.Viewer, bool) {
	switch {
	case a.Role == adminmodels.RoleSuperAdmin:
		return eventmodels.Viewer{}, true
	case a.Role == adminmodels.RoleBrand && a.BrandID != "":
		return eventmodels.Viewer{BrandID: a.BrandID}, true
	case a.Role == adminmodels.RolePublisher && a.PublisherID != "":
		return eventmodels.Viewer{PublisherID: a.PublisherID}, true
	default:
		return eventmodels.Viewer{}, false
	}
}
