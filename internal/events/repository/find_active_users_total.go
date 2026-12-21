package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

const findActiveUsersTotalSQL = `
	SELECT count(DISTINCT partner_user_id)
	FROM sdk_daily_users
	WHERE publisher_id = $1 AND day BETWEEN $2::date AND $3::date
	  AND ($4 = '' OR app_id = $4) AND ($5 = '' OR environment = $5)`

func FindActiveUsersTotal(ctx context.Context, q Querier, f models.SummaryFilter) (int64, error) {
	var n int64
	err := q.QueryRow(ctx, findActiveUsersTotalSQL, f.PublisherID, f.From, f.To, f.AppID, f.Environment).Scan(&n)
	return n, err
}
