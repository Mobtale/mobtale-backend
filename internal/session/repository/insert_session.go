package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

// Expiry is set from the database clock so every API instance agrees on it.
const insertSessionSQL = `
	INSERT INTO sdk_sessions (id, token_hash, partner_user_id, publisher_id, app_id, credential_id, environment, expires_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, now() + $8::bigint * interval '1 microsecond')
	RETURNING expires_at`

func InsertSession(ctx context.Context, q Querier, s models.NewSession, tokenHash string) (time.Time, error) {
	var expiresAt time.Time
	err := q.QueryRow(ctx, insertSessionSQL,
		s.ID, tokenHash, s.PartnerUserID, s.PublisherID, s.AppID, s.CredentialID, s.Environment, s.TTL.Microseconds(),
	).Scan(&expiresAt)
	return expiresAt, err
}
