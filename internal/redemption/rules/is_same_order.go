package rules

import "github.com/Mobtale/mobtale-backend/internal/redemption/models"

// IsSameOrder reports whether a repeated reservation of an orderRef asks for
// what the first one got, so it may be answered with the first one.
func IsSameOrder(r models.Redemption, partnerUserID string, amountCredits int64) bool {
	return r.PartnerUserID == partnerUserID && r.AmountCredits == amountCredits
}
