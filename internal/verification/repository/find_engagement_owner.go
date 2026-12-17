package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

const findEngagementOwnerSQL = `SELECT partner_user_id FROM engagements WHERE id = $1`

// FindEngagementOwner returns the partner user who started an engagement,
// and false for an unknown id.
func FindEngagementOwner(ctx context.Context, q Querier, id string) (string, bool, error) {
	var owner string
	err := q.QueryRow(ctx, findEngagementOwnerSQL, id).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return owner, err == nil, err
}
