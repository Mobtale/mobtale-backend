package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

// COALESCE keeps the first revocation time, so revoking twice changes nothing.
const revokeAPICredentialSQL = `
	UPDATE api_credentials
	SET revoked_at = COALESCE(revoked_at, now())
	WHERE id = $1
	RETURNING id, app_id, environment, secret_prefix, created_at, revoked_at`

func RevokeAPICredential(ctx context.Context, q Querier, credentialID string) (models.APICredential, error) {
	var c models.APICredential
	err := q.QueryRow(ctx, revokeAPICredentialSQL, credentialID).
		Scan(&c.ID, &c.AppID, &c.Environment, &c.SecretPrefix, &c.CreatedAt, &c.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.APICredential{}, models.ErrCredentialNotFound
	}
	return c, err
}
