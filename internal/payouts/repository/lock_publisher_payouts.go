package repository

import "context"

// lockPublisherPayoutsSQL serialises one publisher's payouts, so each reads
// the balances the one before it left.
const lockPublisherPayoutsSQL = `SELECT pg_advisory_xact_lock(hashtext('publisher_payouts:' || $1))`

func LockPublisherPayouts(ctx context.Context, q Querier, publisherID string) error {
	_, err := q.Exec(ctx, lockPublisherPayoutsSQL, publisherID)
	return err
}
