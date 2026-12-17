package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

const countRecentSessionsByUserSQL = `
	SELECT count(*), COALESCE(EXTRACT(EPOCH FROM min(created_at) + $2::bigint * interval '1 microsecond' - now()) * 1000000, 0)::bigint
	FROM sdk_sessions
	WHERE partner_user_id = $1 AND created_at > now() - $2::bigint * interval '1 microsecond'`

func CountRecentSessionsByUser(ctx context.Context, q Querier, partnerUserID string, window time.Duration) (models.RecentSessions, error) {
	return countRecentSessions(ctx, q, countRecentSessionsByUserSQL, partnerUserID, window)
}
