package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const insertAPICredentialSQL = `
	INSERT INTO api_credentials (id, app_id, environment, secret_hash, secret_prefix)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING created_at`

func InsertAPICredential(ctx context.Context, q Querier, credential models.APICredential, secretHash string) (models.APICredential, error) {
	err := q.QueryRow(ctx, insertAPICredentialSQL,
		credential.ID, credential.AppID, credential.Environment, secretHash, credential.SecretPrefix,
	).Scan(&credential.CreatedAt)
	if isForeignKeyViolation(err) {
		return models.APICredential{}, models.ErrAppNotFound
	}
	return credential, err
}
