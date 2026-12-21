package rules

import "github.com/Mobtale/mobtale-backend/internal/support/models"

// CanSee is whether the caller may read and act on the ticket: Mobtale sees
// every ticket, a brand or publisher only its own.
func CanSee(c models.Caller, t models.Ticket) bool {
	return c.Mobtale || (c.Owner.ID != "" && c.Owner == t.Owner)
}
