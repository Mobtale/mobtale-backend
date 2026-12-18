package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
)

// FinishAudit records the change's HTTP status. An entry already finished
// keeps its first status.
func (a *Admin) FinishAudit(ctx context.Context, id int64, status int, now time.Time) error {
	if err := repository.FinishAuditEntry(ctx, a.pool, id, status, now.UTC().Truncate(time.Microsecond)); err != nil {
		return fmt.Errorf("finish audit entry: %w", err)
	}
	return nil
}
