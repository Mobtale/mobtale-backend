package repository

import "context"

// Locks every user of one brand or publisher in id order. Team changes take
// this lock first, so two owners changing each other wait in turn instead of
// deadlocking on each other's rows.
const lockTeamSQL = `
	SELECT id FROM dashboard_users
	WHERE ($1 <> '' AND brand_id = $1) OR ($2 <> '' AND publisher_id = $2)
	ORDER BY id
	FOR UPDATE`

func LockTeam(ctx context.Context, q Querier, brandID, publisherID string) error {
	rows, err := q.Query(ctx, lockTeamSQL, brandID, publisherID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
	}
	return rows.Err()
}
