package rules

import "github.com/Mobtale/mobtale-backend/internal/webhooks/models"

func NewEventID() string {
	return newID(models.IDPrefixEvent)
}
