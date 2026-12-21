package repository

import "context"

// Once per user, app, environment and business day; later sessions that day change nothing.
const recordDailyUserSQL = `
	INSERT INTO sdk_daily_users (day, app_id, environment, partner_user_id, publisher_id)
	VALUES ((now() AT TIME ZONE $5)::date, $2, $3, $4, $1)
	ON CONFLICT DO NOTHING`

func RecordDailyUser(ctx context.Context, q Querier, publisherID, appID, environment, partnerUserID, zone string) error {
	_, err := q.Exec(ctx, recordDailyUserSQL, publisherID, appID, environment, partnerUserID, zone)
	return err
}
