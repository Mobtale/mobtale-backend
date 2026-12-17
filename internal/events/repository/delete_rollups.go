package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

const deleteRollupsSQL = `DELETE FROM sdk_event_daily_rollups WHERE day BETWEEN $1::date AND $2::date`

// DeleteRollups removes the summaries of every day in days.
func DeleteRollups(ctx context.Context, q Querier, days models.DayRange) error {
	_, err := q.Exec(ctx, deleteRollupsSQL, days.FirstDay, days.LastDay)
	return err
}
