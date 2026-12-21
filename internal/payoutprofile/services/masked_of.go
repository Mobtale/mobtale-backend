package services

import "github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"

func maskedOf(p models.SealedProfile) models.MaskedProfile {
	return models.MaskedProfile{
		PublisherID: p.PublisherID, AccountHolderName: p.AccountHolderName, RegisteredAddress: p.RegisteredAddress, AccountLast4: p.AccountLast4, IFSC: p.IFSC,
		PANLast4: p.PANLast4, GSTINLast4: p.GSTINLast4, UpdatedAt: p.UpdatedAt, UpdatedByName: p.UpdatedByName,
	}
}
