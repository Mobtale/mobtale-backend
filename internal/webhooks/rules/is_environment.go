package rules

import "github.com/Mobtale/mobtale-backend/internal/webhooks/models"

func IsEnvironment(env string) bool {
	return env == models.EnvironmentSandbox || env == models.EnvironmentLive
}
