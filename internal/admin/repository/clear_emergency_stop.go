package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

const clearEmergencyStopSQL = `
	UPDATE emergency_stops SET cleared_by = $1, cleared_at = greatest($2, started_at)
	WHERE cleared_at IS NULL
	RETURNING id`

// ClearEmergencyStop reports whether a stop was active.
func ClearEmergencyStop(ctx context.Context, q Querier, actorID string, at time.Time) (bool, error) {
	var id string
	err := q.QueryRow(ctx, clearEmergencyStopSQL, actorID, at).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
