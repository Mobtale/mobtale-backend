package rules

import "github.com/Mobtale/mobtale-backend/internal/admin/models"

func IsTeamRole(role string) bool {
	switch role {
	case models.TeamOwner, models.TeamEditor, models.TeamViewer:
		return true
	}
	return false
}
