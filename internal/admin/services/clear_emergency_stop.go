package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
)

// ClearEmergencyStop lets gigs serve again. Clearing with no active stop
// changes nothing.
func (a *Admin) ClearEmergencyStop(ctx context.Context, actorID string, now time.Time) (models.EmergencyStopState, error) {
	if _, err := repository.ClearEmergencyStop(ctx, a.pool, actorID, now.UTC().Truncate(time.Microsecond)); err != nil {
		return models.EmergencyStopState{}, fmt.Errorf("clear emergency stop: %w", err)
	}
	return a.EmergencyStopState(ctx)
}
