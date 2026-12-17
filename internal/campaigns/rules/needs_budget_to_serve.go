package rules

import "github.com/Mobtale/mobtale-backend/internal/campaigns/models"

// A campaign may only start or restart serving with enough budget for at
// least one engagement, so the first verified gig can always be paid.
func NeedsBudgetToServe(action string) bool {
	return action == models.ActionApprove || action == models.ActionResume
}
