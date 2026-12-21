package services

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/rules"
)

func (s *PayoutProfiles) seal(editor models.Editor, c models.ProfileChange, now time.Time) (models.SealedProfile, error) {
	key, publisher := s.settings.Key, editor.PublisherID
	account, err := rules.Seal(key, c.AccountNumber, rules.SealLabel(publisher, rules.FieldAccountNumber))
	if err != nil {
		return models.SealedProfile{}, err
	}
	pan, err := rules.Seal(key, c.PAN, rules.SealLabel(publisher, rules.FieldPAN))
	if err != nil {
		return models.SealedProfile{}, err
	}
	var gstin []byte
	if c.GSTIN != "" {
		if gstin, err = rules.Seal(key, c.GSTIN, rules.SealLabel(publisher, rules.FieldGSTIN)); err != nil {
			return models.SealedProfile{}, err
		}
	}
	return models.SealedProfile{
		PublisherID: publisher, AccountHolderName: c.AccountHolderName, RegisteredAddress: c.RegisteredAddress,
		AccountNumberSealed: account, AccountLast4: rules.LastCharacters(c.AccountNumber), IFSC: c.IFSC,
		PANSealed: pan, PANLast4: rules.LastCharacters(c.PAN), GSTINSealed: gstin, GSTINLast4: rules.LastCharacters(c.GSTIN),
		KeyVersion: s.settings.KeyVersion, UpdatedAt: now, UpdatedBy: editor.UserID,
	}, nil
}
