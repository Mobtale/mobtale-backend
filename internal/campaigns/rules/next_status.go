package rules

import "github.com/Mobtale/mobtale-backend/internal/campaigns/models"

// Ending is final; nothing leaves ended.
var transitions = map[string]map[string]string{
	models.ActionApprove: {models.StatusDraft: models.StatusActive},
	models.ActionPause:   {models.StatusActive: models.StatusPaused},
	models.ActionResume:  {models.StatusPaused: models.StatusActive},
	models.ActionEnd: {
		models.StatusDraft:  models.StatusEnded,
		models.StatusActive: models.StatusEnded,
		models.StatusPaused: models.StatusEnded,
	},
}

func NextStatus(current, action string) (string, error) {
	from, known := transitions[action]
	if !known {
		return "", models.ErrUnknownAction
	}
	next, allowed := from[current]
	if !allowed {
		return "", models.ErrStatusConflict
	}
	return next, nil
}
