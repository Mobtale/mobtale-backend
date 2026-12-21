package repository

import "context"

// Active owners of one brand or publisher. Locks them, so two owners can't
// each remove the other at once.
const countActiveOwnersSQL = `
	SELECT count(*) FROM (
		SELECT id FROM dashboard_users
		WHERE team_role = 'owner' AND disabled_at IS NULL
		  AND (($1 <> '' AND brand_id = $1) OR ($2 <> '' AND publisher_id = $2))
		FOR UPDATE
	) owners`

func CountActiveOwners(ctx context.Context, q Querier, brandID, publisherID string) (int, error) {
	var n int
	err := q.QueryRow(ctx, countActiveOwnersSQL, brandID, publisherID).Scan(&n)
	return n, err
}
