package rules

import "github.com/Mobtale/mobtale-backend/internal/campaigns/models"

func IsKnownPhase(phase string) bool {
	switch phase {
	case models.PhaseUpcoming, models.PhaseRunning, models.PhasePaused, models.PhaseEnded:
		return true
	}
	return false
}
