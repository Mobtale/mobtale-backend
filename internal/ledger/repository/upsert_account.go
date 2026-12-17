package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

const upsertAccountSQL = `
	INSERT INTO ledger_accounts (type, owner_ref, currency, allow_negative)
	VALUES ($1, $2, $3, $4)
	ON CONFLICT (type, owner_ref, currency) DO UPDATE SET type = EXCLUDED.type
	RETURNING id, type, owner_ref, currency, balance, allow_negative`

func UpsertAccount(ctx context.Context, q Querier, accountType, ownerRef, currency string, allowNegative bool) (models.Account, error) {
	var a models.Account
	err := q.QueryRow(ctx, upsertAccountSQL, accountType, ownerRef, currency, allowNegative).
		Scan(&a.ID, &a.Type, &a.OwnerRef, &a.Currency, &a.Balance, &a.AllowNegative)
	return a, err
}
