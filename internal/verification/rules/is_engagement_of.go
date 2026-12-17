package rules

import "github.com/Mobtale/mobtale-backend/internal/verification/models"

// IsEngagementOf says whether e was started by this session's user in this app.
func IsEngagementOf(e models.Engagement, r models.Requester) bool {
	return e.PartnerUserID == r.PartnerUserID && e.AppID == r.AppID && e.Environment == r.Environment
}
