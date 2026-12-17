package rules

import "github.com/Mobtale/mobtale-backend/internal/decisioning/models"

// IsIssuedTo says whether the delivery was issued to this session's user,
// publisher, app and environment, expired or not.
func IsIssuedTo(d models.Delivery, r models.Requester) bool {
	return d.PartnerUserID == r.PartnerUserID &&
		d.PublisherID == r.PublisherID &&
		d.AppID == r.AppID &&
		d.Environment == r.Environment
}
