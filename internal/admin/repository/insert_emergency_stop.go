package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

const insertEmergencyStopSQL = `
	INSERT INTO emergency_stops (id, reason, started_by, started_at)
	VALUES ($1, $2, $3, $4)
	ON CONFLICT ((true)) WHERE cleared_at IS NULL DO NOTHING`

// InsertEmergencyStop reports whether the stop was written; false means
// another stop is already active.
func InsertEmergencyStop(ctx context.Context, q Querier, s models.EmergencyStop) (bool, error) {
	tag, err := q.Exec(ctx, insertEmergencyStopSQL, s.ID, s.Reason, s.StartedBy, s.StartedAt)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
