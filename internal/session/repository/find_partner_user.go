package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

const findPartnerUserSQL = `
	SELECT id FROM partner_users
	WHERE publisher_id = $1 AND environment = $2 AND partner_user_ref = $3`

// FindPartnerUser returns the id of a user the partner has sent before, and
// false for one it never has. It never creates the user.
func FindPartnerUser(ctx context.Context, q Querier, publisherID, environment, partnerUserRef string) (string, bool, error) {
	var id string
	err := q.QueryRow(ctx, findPartnerUserSQL, publisherID, environment, partnerUserRef).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return id, err == nil, err
}
