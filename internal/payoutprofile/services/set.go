package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/repository"
	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/rules"
)

// Set replaces a publisher's details. Only a team owner may, and the team
// and Mobtale are told in the same transaction, since a changed bank account
// is how payout fraud starts.
func (s *PayoutProfiles) Set(ctx context.Context, editor models.Editor, change models.ProfileChange, now time.Time) (models.MaskedProfile, error) {
	if !editor.Owner {
		return models.MaskedProfile{}, models.ErrNotOwner
	}
	tidy, err := rules.CheckProfileChange(change)
	if err != nil {
		return models.MaskedProfile{}, err
	}
	sealed, err := s.seal(editor, tidy, now)
	if err != nil {
		return models.MaskedProfile{}, err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := repository.UpsertProfile(ctx, tx, sealed); err != nil {
			return fmt.Errorf("upsert payout profile: %w", err)
		}
		return s.notifier.ProfileChanged(ctx, tx, models.ChangeNotice{PublisherID: editor.PublisherID, ChangedBy: editor.UserName, ChangedAt: now})
	})
	if err != nil {
		return models.MaskedProfile{}, err
	}
	sealed.UpdatedByName = editor.UserName
	return maskedOf(sealed), nil
}
