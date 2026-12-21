package repository

import "context"

const setOrderTotalSQL = `UPDATE redemptions SET order_total_paise = $2 WHERE id = $1`

// SetOrderTotal keeps the partner's order total with a redemption being confirmed. Callers hold the row's lock.
func SetOrderTotal(ctx context.Context, q Querier, id string, orderTotalPaise int64) error {
	_, err := q.Exec(ctx, setOrderTotalSQL, id, orderTotalPaise)
	return err
}
