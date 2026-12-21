package rules

import "github.com/Mobtale/mobtale-backend/internal/notices/models"

func IsAudience(audience string) bool {
	switch audience {
	case models.AudienceEveryone, models.AudienceBrands, models.AudiencePublishers:
		return true
	}
	return false
}
