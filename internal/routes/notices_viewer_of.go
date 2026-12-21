package routes

import (
	adminmodels "github.com/Mobtale/mobtale-backend/internal/admin/models"
	noticemodels "github.com/Mobtale/mobtale-backend/internal/notices/models"
)

// noticesViewerOf turns a dashboard actor into whose notifications and which
// announcements it reads. A brand or publisher actor with no id of its own
// reads nothing.
func noticesViewerOf(a adminmodels.Actor) (noticemodels.Viewer, bool) {
	switch {
	case a.Role == adminmodels.RoleSuperAdmin:
		return noticemodels.Viewer{UserID: a.ID, Owner: noticemodels.Owner{Kind: noticemodels.OwnerMobtale}}, true
	case a.Role == adminmodels.RoleBrand && a.BrandID != "":
		return noticemodels.Viewer{UserID: a.ID, Owner: noticemodels.Owner{Kind: noticemodels.OwnerBrand, ID: a.BrandID}, Audience: noticemodels.AudienceBrands}, true
	case a.Role == adminmodels.RolePublisher && a.PublisherID != "":
		return noticemodels.Viewer{UserID: a.ID, Owner: noticemodels.Owner{Kind: noticemodels.OwnerPublisher, ID: a.PublisherID}, Audience: noticemodels.AudiencePublishers}, true
	default:
		return noticemodels.Viewer{}, false
	}
}
