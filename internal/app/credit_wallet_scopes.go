package app

import (
	"context"

	creditmodels "github.com/Mobtale/mobtale-backend/internal/credits/models"
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
)

// CreditWalletScopes tells credits which publisher and environment a user's
// wallet belongs to.
type CreditWalletScopes struct {
	Sessions *sessionservices.Sessions
}

func (s CreditWalletScopes) WalletScope(ctx context.Context, partnerUserID string) (creditmodels.WalletScope, error) {
	scope, err := s.Sessions.PartnerUserScope(ctx, partnerUserID)
	if err != nil {
		return creditmodels.WalletScope{}, err
	}
	return creditmodels.WalletScope{PublisherID: scope.PublisherID, Environment: scope.Environment}, nil
}
