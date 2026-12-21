package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

func (a *Admin) startSession(ctx context.Context, tx pgx.Tx, u models.DashboardUser, now time.Time) (models.Session, error) {
	at := now.UTC().Truncate(time.Microsecond)
	token, expiresAt := rules.NewSessionToken(), at.Add(a.settings.SessionTTL)
	if err := repository.DeleteExpiredSessions(ctx, tx, u.ID, at); err != nil {
		return models.Session{}, fmt.Errorf("delete expired sessions: %w", err)
	}
	if err := repository.InsertSession(ctx, tx, rules.HashToken(token), u.ID, at, expiresAt); err != nil {
		return models.Session{}, fmt.Errorf("insert session: %w", err)
	}
	u.Invited = false
	return models.Session{Token: token, ExpiresAt: expiresAt, Actor: rules.ActorOf(u)}, nil
}
