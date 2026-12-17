package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// Days are counted by when the server received each event, in the business
// time zone ($3), because the SDK's clock is not trusted.
const insertRollupsSQL = `
	INSERT INTO sdk_event_daily_rollups
		(day, publisher_id, app_id, environment, campaign_id, name, events, users, sessions)
	SELECT (e.received_at AT TIME ZONE $3)::date, e.publisher_id, e.app_id, e.environment, d.campaign_id, e.name,
	       count(*), count(DISTINCT e.partner_user_id), count(DISTINCT e.session_id)
	FROM sdk_events e
	LEFT JOIN deliveries d ON d.id = e.delivery_id
	WHERE e.received_at >= $1 AND e.received_at < $2
	GROUP BY 1, e.publisher_id, e.app_id, e.environment, d.campaign_id, e.name`

// InsertRollups counts the events received in days and returns how many
// summary rows it wrote.
func InsertRollups(ctx context.Context, q Querier, days models.DayRange, zone string) (int, error) {
	tag, err := q.Exec(ctx, insertRollupsSQL, days.Start, days.End, zone)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}
