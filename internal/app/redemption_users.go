package app

import (
	"context"
	"errors"

	redemptionmodels "github.com/Mobtale/mobtale-backend/internal/redemption/models"
	sessionmodels "github.com/Mobtale/mobtale-backend/internal/session/models"
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
)

// RedemptionUsers finds the user a partner names in a redemption.
type RedemptionUsers struct {
	Sessions *sessionservices.Sessions
}

func (u RedemptionUsers) FindPartnerUserID(ctx context.Context, c redemptionmodels.Caller, partnerUserRef string) (string, bool, error) {
	id, found, err := u.Sessions.FindPartnerUserID(ctx, sessionmodels.Partner{PublisherID: c.PublisherID, Environment: c.Environment}, partnerUserRef)
	if errors.Is(err, sessionmodels.ErrInvalidPartnerUserRef) {
		return "", false, redemptionmodels.ErrInvalidPartnerUserRef
	}
	return id, found, err
}
