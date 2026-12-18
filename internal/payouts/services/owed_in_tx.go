package services

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// owedInTx is what the publisher's owed accounts hold now: redeemed, then
// revenue share.
func (s *Payouts) owedInTx(ctx context.Context, tx pgx.Tx, a owedAccounts) (redeemedPaise, payablePaise int64, err error) {
	redeemedPaise, err = s.ledger.BalanceInTx(ctx, tx, a.redeemed.ID)
	if err != nil {
		return 0, 0, err
	}
	payablePaise, err = s.ledger.BalanceInTx(ctx, tx, a.payable.ID)
	return redeemedPaise, payablePaise, err
}
