package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

const countRecentDecisionsSQL = `
	SELECT count(*), coalesce(min(created_at), $2)
	FROM ad_decisions WHERE partner_user_id = $1 AND created_at > $2`

// CountRecentDecisions counts the user's ad requests after since.
func CountRecentDecisions(ctx context.Context, q Querier, partnerUserID string, since time.Time) (models.RecentRequests, error) {
	var recent models.RecentRequests
	err := q.QueryRow(ctx, countRecentDecisionsSQL, partnerUserID, since).Scan(&recent.Count, &recent.Oldest)
	return recent, err
}
