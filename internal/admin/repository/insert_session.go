package repository

import (
	"context"
	"time"
)

const insertSessionSQL = `INSERT INTO dashboard_sessions (token_hash, user_id, created_at, expires_at) VALUES ($1, $2, $3, $4)`

func InsertSession(ctx context.Context, q Querier, tokenHash, userID string, createdAt, expiresAt time.Time) error {
	_, err := q.Exec(ctx, insertSessionSQL, tokenHash, userID, createdAt, expiresAt)
	return err
}
