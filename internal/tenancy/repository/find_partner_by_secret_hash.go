package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const findPartnerBySecretHashSQL = `
	SELECT a.publisher_id, c.app_id, c.environment, c.id
	FROM api_credentials c
	JOIN apps a ON a.id = c.app_id
	WHERE c.secret_hash = $1 AND c.revoked_at IS NULL`

func FindPartnerBySecretHash(ctx context.Context, q Querier, secretHash string) (models.PartnerIdentity, error) {
	var p models.PartnerIdentity
	err := q.QueryRow(ctx, findPartnerBySecretHashSQL, secretHash).
		Scan(&p.PublisherID, &p.AppID, &p.Environment, &p.CredentialID)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.PartnerIdentity{}, models.ErrInvalidSecret
	}
	return p, err
}
