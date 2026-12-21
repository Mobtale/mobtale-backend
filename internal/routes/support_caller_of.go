package routes

import (
	adminmodels "github.com/Mobtale/mobtale-backend/internal/admin/models"
	supportmodels "github.com/Mobtale/mobtale-backend/internal/support/models"
)

// supportCallerOf turns a dashboard actor into a support caller. A brand or
// publisher actor with no id of its own gets nothing.
func supportCallerOf(a adminmodels.Actor) (supportmodels.Caller, bool) {
	switch {
	case a.Role == adminmodels.RoleSuperAdmin:
		return supportmodels.Caller{UserID: a.ID, Name: a.Name, Mobtale: true}, true
	case a.Role == adminmodels.RoleBrand && a.BrandID != "":
		return supportmodels.Caller{UserID: a.ID, Name: a.Name, Owner: supportmodels.Owner{Kind: supportmodels.OwnerBrand, ID: a.BrandID}}, true
	case a.Role == adminmodels.RolePublisher && a.PublisherID != "":
		return supportmodels.Caller{UserID: a.ID, Name: a.Name, Owner: supportmodels.Owner{Kind: supportmodels.OwnerPublisher, ID: a.PublisherID}}, true
	default:
		return supportmodels.Caller{}, false
	}
}
