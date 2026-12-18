package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

// Only the prefix is stored next to the hash; the secret itself is never kept.
const findAppCredentialsSQL = `
	SELECT id, app_id, environment, secret_prefix, created_at, revoked_at FROM api_credentials
	WHERE app_id = $1
	ORDER BY created_at, id`

func FindAppCredentials(ctx context.Context, q Querier, appID string) ([]models.APICredential, error) {
	rows, err := q.Query(ctx, findAppCredentialsSQL, appID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	credentials := []models.APICredential{}
	for rows.Next() {
		var c models.APICredential
		if err := rows.Scan(&c.ID, &c.AppID, &c.Environment, &c.SecretPrefix, &c.CreatedAt, &c.RevokedAt); err != nil {
			return nil, err
		}
		credentials = append(credentials, c)
	}
	return credentials, rows.Err()
}
