package rules

import "github.com/Mobtale/mobtale-backend/internal/campaigns/models"

// StopsServing reports whether moving from one status to the next takes a
// live campaign off publishers' apps.
func StopsServing(from, next string) bool {
	return from == models.StatusActive && (next == models.StatusPaused || next == models.StatusEnded)
}
