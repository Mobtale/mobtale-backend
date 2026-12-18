package repository

import "context"

const isEmergencyStopActiveSQL = `SELECT EXISTS (SELECT 1 FROM emergency_stops WHERE cleared_at IS NULL)`

func IsEmergencyStopActive(ctx context.Context, q Querier) (bool, error) {
	var active bool
	err := q.QueryRow(ctx, isEmergencyStopActiveSQL).Scan(&active)
	return active, err
}
