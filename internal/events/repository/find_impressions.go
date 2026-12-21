package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// Gig impressions from the daily rollups, which the worker rebuilds every few minutes.
const findImpressionsSQL = `
	SELECT coalesce(sum(events), 0)::bigint
	FROM sdk_event_daily_rollups
	WHERE name = 'gig_impression' AND publisher_id = $3 AND day BETWEEN $1::date AND $2::date
	  AND ($4 = '' OR app_id = $4) AND ($5 = '' OR environment = $5) AND ($6 = '' OR campaign_id = $6)`

func FindImpressions(ctx context.Context, q Querier, f models.SummaryFilter, days models.DayRange) (int64, error) {
	var impressions int64
	err := q.QueryRow(ctx, findImpressionsSQL, days.FirstDay, days.LastDay, f.PublisherID, f.AppID, f.Environment, f.CampaignID).Scan(&impressions)
	return impressions, err
}
