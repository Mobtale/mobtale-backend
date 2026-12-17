package rules

import "github.com/Mobtale/mobtale-backend/internal/tenancy/models"

func ValidatePlatform(platform string) error {
	switch platform {
	case models.PlatformAndroid, models.PlatformIOS, models.PlatformWeb:
		return nil
	}
	return models.ErrInvalidPlatform
}
