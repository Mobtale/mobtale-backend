package rules

import "github.com/Mobtale/mobtale-backend/internal/campaigns/models"

func ValidateGigType(gigType string) error {
	if gigType != models.GigTypeVideoPoll {
		return models.ErrInvalidGigType
	}
	return nil
}
