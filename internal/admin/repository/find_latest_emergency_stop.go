package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

// An active stop sorts first, since at most one is active and it is the
// newest by the time it was started.
const findLatestEmergencyStopSQL = `SELECT ` + emergencyStopColumns + `
	FROM emergency_stops ORDER BY (cleared_at IS NULL) DESC, started_at DESC, id DESC LIMIT 1`

// FindLatestEmergencyStop returns nil when there has never been a stop.
func FindLatestEmergencyStop(ctx context.Context, q Querier) (*models.EmergencyStop, error) {
	s, err := scanEmergencyStop(q.QueryRow(ctx, findLatestEmergencyStopSQL))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}
