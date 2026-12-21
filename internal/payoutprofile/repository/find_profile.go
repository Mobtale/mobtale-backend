package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
)

const findProfileSQL = `
	SELECT p.publisher_id, p.account_holder_name, p.registered_address, p.account_number_sealed, p.account_last4, p.ifsc,
	       p.pan_sealed, p.pan_last4, p.gstin_sealed, coalesce(p.gstin_last4, ''), p.key_version, p.updated_at,
	       p.updated_by, coalesce(u.name, '')
	FROM payout_profiles p
	LEFT JOIN dashboard_users u ON u.id = p.updated_by
	WHERE p.publisher_id = $1`

func FindProfile(ctx context.Context, q Querier, publisherID string) (models.SealedProfile, error) {
	var p models.SealedProfile
	err := q.QueryRow(ctx, findProfileSQL, publisherID).Scan(&p.PublisherID, &p.AccountHolderName, &p.RegisteredAddress, &p.AccountNumberSealed,
		&p.AccountLast4, &p.IFSC, &p.PANSealed, &p.PANLast4, &p.GSTINSealed, &p.GSTINLast4, &p.KeyVersion, &p.UpdatedAt,
		&p.UpdatedBy, &p.UpdatedByName)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.SealedProfile{}, models.ErrNotFound
	}
	return p, err
}
