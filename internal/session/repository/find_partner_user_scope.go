package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

const findPartnerUserScopeSQL = `SELECT publisher_id, environment FROM partner_users WHERE id = $1`

// FindPartnerUserScope is the publisher and environment of a user, or
// ErrPartnerUserNotFound.
func FindPartnerUserScope(ctx context.Context, q Querier, partnerUserID string) (models.PartnerUserScope, error) {
	var s models.PartnerUserScope
	err := q.QueryRow(ctx, findPartnerUserScopeSQL, partnerUserID).Scan(&s.PublisherID, &s.Environment)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.PartnerUserScope{}, models.ErrPartnerUserNotFound
	}
	return s, err
}
