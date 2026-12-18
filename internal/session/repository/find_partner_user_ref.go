package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

const findPartnerUserRefSQL = `SELECT partner_user_ref FROM partner_users WHERE id = $1`

// FindPartnerUserRef is the partner's own ref for a user, or ErrPartnerUserNotFound.
func FindPartnerUserRef(ctx context.Context, q Querier, partnerUserID string) (string, error) {
	var ref string
	err := q.QueryRow(ctx, findPartnerUserRefSQL, partnerUserID).Scan(&ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", models.ErrPartnerUserNotFound
	}
	return ref, err
}
