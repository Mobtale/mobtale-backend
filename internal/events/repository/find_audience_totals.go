package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// Users are partner users, so one person counts once per publisher and
// environment. Counted from deliveries made and engagements started or
// verified within the range.
const findAudienceTotalsSQL = `
	WITH reached AS (
		SELECT DISTINCT partner_user_id FROM deliveries
		WHERE publisher_id = $3 AND created_at >= $1 AND created_at < $2
		  AND ($4 = '' OR app_id = $4) AND ($5 = '' OR environment = $5) AND ($6 = '' OR campaign_id = $6)
	), started AS (
		SELECT DISTINCT partner_user_id FROM engagements
		WHERE publisher_id = $3 AND started_at >= $1 AND started_at < $2
		  AND ($4 = '' OR app_id = $4) AND ($5 = '' OR environment = $5) AND ($6 = '' OR campaign_id = $6)
	), verified AS (
		SELECT partner_user_id, count(*) AS engagements FROM engagements
		WHERE publisher_id = $3 AND status = 'verified' AND reversed_at IS NULL
		  AND completed_at >= $1 AND completed_at < $2
		  AND ($4 = '' OR app_id = $4) AND ($5 = '' OR environment = $5) AND ($6 = '' OR campaign_id = $6)
		GROUP BY partner_user_id
	)
	SELECT (SELECT count(*) FROM reached), (SELECT count(*) FROM started), (SELECT count(*) FROM verified),
	       (SELECT count(*) FROM verified WHERE engagements > 1), (SELECT coalesce(sum(engagements), 0)::bigint FROM verified)`

func FindAudienceTotals(ctx context.Context, q Querier, f models.SummaryFilter, days models.DayRange) (models.AudienceTotals, error) {
	var t models.AudienceTotals
	err := q.QueryRow(ctx, findAudienceTotalsSQL, days.Start, days.End, f.PublisherID, f.AppID, f.Environment, f.CampaignID).
		Scan(&t.UsersReached, &t.UsersStarted, &t.UsersVerified, &t.RepeatUsers, &t.Verified)
	return t, err
}
