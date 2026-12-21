package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const findCredentialAppSQL = `SELECT app_id FROM api_credentials WHERE id = $1`

func FindCredentialApp(ctx context.Context, q Querier, credentialID string) (string, error) {
	var appID string
	err := q.QueryRow(ctx, findCredentialAppSQL, credentialID).Scan(&appID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", models.ErrCredentialNotFound
	}
	return appID, err
}
