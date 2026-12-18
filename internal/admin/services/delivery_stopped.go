package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
)

// DeliveryStopped says whether an emergency stop is active.
func (a *Admin) DeliveryStopped(ctx context.Context) (bool, error) {
	active, err := repository.IsEmergencyStopActive(ctx, a.pool)
	if err != nil {
		return false, fmt.Errorf("read emergency stop: %w", err)
	}
	return active, nil
}
