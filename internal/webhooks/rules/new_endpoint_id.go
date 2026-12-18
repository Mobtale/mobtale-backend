package rules

import "github.com/Mobtale/mobtale-backend/internal/webhooks/models"

func NewEndpointID() string {
	return newID(models.IDPrefixEndpoint)
}
