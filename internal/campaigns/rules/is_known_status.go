package rules

import "github.com/Mobtale/mobtale-backend/internal/campaigns/models"

func IsKnownStatus(status string) bool {
	switch status {
	case models.StatusDraft, models.StatusActive, models.StatusPaused, models.StatusEnded:
		return true
	}
	return false
}
