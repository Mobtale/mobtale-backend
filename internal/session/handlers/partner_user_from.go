package handlers

import "context"

// PartnerUserFrom returns the user RequirePartnerUser found: an id, or "" for
// a user the partner has never sent.
func PartnerUserFrom(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(partnerUserContextKey{}).(string)
	return id, ok
}
