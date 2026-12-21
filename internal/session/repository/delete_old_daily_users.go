package repository

import (
	"context"
	"time"
)

const deleteOldDailyUsersSQL = `
	WITH doomed AS (
		SELECT app_id, environment, day, partner_user_id FROM sdk_daily_users
		WHERE day < (now() - $1::bigint * interval '1 microsecond')::date
		LIMIT $2
	)
	DELETE FROM sdk_daily_users u USING doomed d
	WHERE u.app_id = d.app_id AND u.environment = d.environment AND u.day = d.day AND u.partner_user_id = d.partner_user_id`

// DeleteOldDailyUsers removes up to batch day rows older than keepFor, and reports how many it removed.
func DeleteOldDailyUsers(ctx context.Context, q Querier, keepFor time.Duration, batch int) (int, error) {
	tag, err := q.Exec(ctx, deleteOldDailyUsersSQL, keepFor.Microseconds(), batch)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}
