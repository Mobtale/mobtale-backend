package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
)

const upsertProfileSQL = `
	INSERT INTO payout_profiles (publisher_id, account_holder_name, registered_address, account_number_sealed, account_last4, ifsc,
	                             pan_sealed, pan_last4, gstin_sealed, gstin_last4, key_version, updated_at, updated_by)
	VALUES ($1, $2, $13, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	ON CONFLICT (publisher_id) DO UPDATE SET
		account_holder_name = EXCLUDED.account_holder_name, registered_address = EXCLUDED.registered_address, account_number_sealed = EXCLUDED.account_number_sealed,
		account_last4 = EXCLUDED.account_last4, ifsc = EXCLUDED.ifsc, pan_sealed = EXCLUDED.pan_sealed,
		pan_last4 = EXCLUDED.pan_last4, gstin_sealed = EXCLUDED.gstin_sealed, gstin_last4 = EXCLUDED.gstin_last4,
		key_version = EXCLUDED.key_version, updated_at = EXCLUDED.updated_at, updated_by = EXCLUDED.updated_by`

func UpsertProfile(ctx context.Context, q Querier, p models.SealedProfile) error {
	_, err := q.Exec(ctx, upsertProfileSQL, p.PublisherID, p.AccountHolderName, p.AccountNumberSealed, p.AccountLast4, p.IFSC,
		p.PANSealed, p.PANLast4, p.GSTINSealed, nullIfEmpty(p.GSTINLast4), p.KeyVersion, p.UpdatedAt, p.UpdatedBy, p.RegisteredAddress)
	return err
}
