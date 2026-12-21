package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/repository"
	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/rules"
)

// Reveal opens a publisher's details in full, for Mobtale to make a bank
// transfer. Callers must audit who asked.
func (s *PayoutProfiles) Reveal(ctx context.Context, publisherID string) (models.Profile, error) {
	p, err := repository.FindProfile(ctx, s.pool, publisherID)
	if err != nil {
		return models.Profile{}, err
	}
	if p.KeyVersion != s.settings.KeyVersion {
		return models.Profile{}, models.ErrUnreadable
	}
	account, err := rules.Open(s.settings.Key, p.AccountNumberSealed, rules.SealLabel(publisherID, rules.FieldAccountNumber))
	if err != nil {
		return models.Profile{}, fmt.Errorf("open account number: %w", err)
	}
	pan, err := rules.Open(s.settings.Key, p.PANSealed, rules.SealLabel(publisherID, rules.FieldPAN))
	if err != nil {
		return models.Profile{}, fmt.Errorf("open PAN: %w", err)
	}
	gstin := ""
	if p.GSTINSealed != nil {
		if gstin, err = rules.Open(s.settings.Key, p.GSTINSealed, rules.SealLabel(publisherID, rules.FieldGSTIN)); err != nil {
			return models.Profile{}, fmt.Errorf("open GSTIN: %w", err)
		}
	}
	return models.Profile{
		PublisherID: publisherID, AccountHolderName: p.AccountHolderName, RegisteredAddress: p.RegisteredAddress, AccountNumber: account, IFSC: p.IFSC,
		PAN: pan, GSTIN: gstin, UpdatedAt: p.UpdatedAt, UpdatedByName: p.UpdatedByName,
	}, nil
}
