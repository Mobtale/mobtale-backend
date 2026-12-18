package routes

import (
	adminmodels "github.com/Mobtale/mobtale-backend/internal/admin/models"
	campaignmodels "github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

// campaignsViewerOf turns a dashboard actor into the campaigns it may see: a
// super admin every brand's, a brand its own, a publisher none.
func campaignsViewerOf(a adminmodels.Actor) (campaignmodels.Viewer, bool) {
	switch {
	case a.Role == adminmodels.RoleSuperAdmin:
		return campaignmodels.Viewer{}, true
	case a.Role == adminmodels.RoleBrand && a.BrandID != "":
		return campaignmodels.Viewer{BrandID: a.BrandID}, true
	default:
		return campaignmodels.Viewer{}, false
	}
}
