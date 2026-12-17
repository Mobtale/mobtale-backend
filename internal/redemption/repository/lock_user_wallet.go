package repository

import "context"

// The namespace keeps these locks apart from any other advisory lock.
const lockUserWalletSQL = `SELECT pg_advisory_xact_lock(hashtext('redemption-wallet'), hashtext($1))`

// LockUserWallet makes a user's reservations and confirmations run one after
// another until the transaction ends, so two orders cannot both spend the
// same credits.
func LockUserWallet(ctx context.Context, q Querier, partnerUserID string) error {
	_, err := q.Exec(ctx, lockUserWalletSQL, partnerUserID)
	return err
}
