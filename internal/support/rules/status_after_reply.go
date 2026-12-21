package rules

import "github.com/Mobtale/mobtale-backend/internal/support/models"

// StatusAfterReply is answered when Mobtale replied and open when the
// customer did, closed tickets included: a reply reopens them.
func StatusAfterReply(fromMobtale bool) string {
	if fromMobtale {
		return models.StatusAnswered
	}
	return models.StatusOpen
}
