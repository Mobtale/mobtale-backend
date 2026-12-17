package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

// A session dies with its API secret: revoking a leaked secret also ends
// every session created with it.
const findSessionByTokenHashSQL = `
	SELECT s.id, s.partner_user_id, s.publisher_id, s.app_id, s.environment
	FROM sdk_sessions s
	JOIN api_credentials c ON c.id = s.credential_id
	WHERE s.token_hash = $1 AND s.expires_at > now() AND c.revoked_at IS NULL`

func FindSessionByTokenHash(ctx context.Context, q Querier, tokenHash string) (models.SessionIdentity, error) {
	var s models.SessionIdentity
	err := q.QueryRow(ctx, findSessionByTokenHashSQL, tokenHash).
		Scan(&s.SessionID, &s.PartnerUserID, &s.PublisherID, &s.AppID, &s.Environment)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.SessionIdentity{}, models.ErrInvalidSession
	}
	return s, err
}
