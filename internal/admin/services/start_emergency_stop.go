package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// StartEmergencyStop stops all gig delivery until the stop is cleared. If a
// stop is already active it is returned unchanged and started is false.
func (a *Admin) StartEmergencyStop(ctx context.Context, actorID, reason string, now time.Time) (stop models.EmergencyStop, started bool, err error) {
	reason, err = rules.CleanReason(reason)
	if err != nil {
		return models.EmergencyStop{}, false, err
	}
	candidate := models.EmergencyStop{
		ID: rules.NewID(models.IDPrefixEmergencyStop), Reason: reason, StartedBy: actorID,
		StartedAt: now.UTC().Truncate(time.Microsecond),
	}
	// A second try covers a stop cleared between our insert and our read.
	for range 2 {
		inserted, err := repository.InsertEmergencyStop(ctx, a.pool, candidate)
		if err != nil {
			return models.EmergencyStop{}, false, fmt.Errorf("insert emergency stop: %w", err)
		}
		if inserted {
			return candidate, true, nil
		}
		latest, err := repository.FindLatestEmergencyStop(ctx, a.pool)
		if err != nil {
			return models.EmergencyStop{}, false, fmt.Errorf("find emergency stop: %w", err)
		}
		if latest != nil && latest.ClearedAt == nil {
			return *latest, false, nil
		}
	}
	return models.EmergencyStop{}, false, fmt.Errorf("start emergency stop: active stop kept changing")
}
