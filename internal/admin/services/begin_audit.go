package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// BeginAudit records an admin change before it runs and returns the entry's
// id for FinishAudit. The caller must not run the change if this fails. Only
// the route and its path values are kept, never the request body.
func (a *Admin) BeginAudit(ctx context.Context, s models.AuditStart, now time.Time) (int64, error) {
	pathValue := s.PathValue
	if pathValue == nil {
		pathValue = func(string) string { return "" }
	}
	id, err := repository.InsertAuditEntry(ctx, a.pool, models.AuditEntry{
		ActorID: s.ActorID, Method: s.Method, Route: rules.RoutePath(s.Pattern),
		Target: rules.RouteTarget(s.Pattern, pathValue), RequestID: s.RequestID,
		CreatedAt: now.UTC().Truncate(time.Microsecond),
	})
	if err != nil {
		return 0, fmt.Errorf("insert audit entry: %w", err)
	}
	return id, nil
}
