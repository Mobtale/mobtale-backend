package rules

import "github.com/Mobtale/mobtale-backend/internal/redemption/models"

// IsOwnedBy reports whether a partner may see a redemption: only the
// publisher, in the environment, that reserved it.
func IsOwnedBy(r models.Redemption, c models.Caller) bool {
	return r.PublisherID == c.PublisherID && r.Environment == c.Environment
}
