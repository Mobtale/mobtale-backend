package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
)

func (a *Admin) EmergencyStopState(ctx context.Context) (models.EmergencyStopState, error) {
	latest, err := repository.FindLatestEmergencyStop(ctx, a.pool)
	if err != nil {
		return models.EmergencyStopState{}, fmt.Errorf("find emergency stop: %w", err)
	}
	return models.EmergencyStopState{Active: latest != nil && latest.ClearedAt == nil, Latest: latest}, nil
}
