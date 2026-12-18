package repository

import "context"

// sumPaidOutSQL also says whether the publisher exists, so an unknown one is
// told apart from one never paid.
const sumPaidOutSQL = `
	SELECT EXISTS (SELECT 1 FROM publishers WHERE id = $1),
	       coalesce((SELECT sum(amount_paise) FROM publisher_payouts WHERE publisher_id = $1), 0)::bigint`

func SumPaidOut(ctx context.Context, q Querier, publisherID string) (exists bool, paidOutPaise int64, err error) {
	err = q.QueryRow(ctx, sumPaidOutSQL, publisherID).Scan(&exists, &paidOutPaise)
	return exists, paidOutPaise, err
}
