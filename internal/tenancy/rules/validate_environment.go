package rules

import "github.com/Mobtale/mobtale-backend/internal/tenancy/models"

func ValidateEnvironment(environment string) error {
	switch environment {
	case models.EnvironmentSandbox, models.EnvironmentLive:
		return nil
	}
	return models.ErrInvalidEnvironment
}
