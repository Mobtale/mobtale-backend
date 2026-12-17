package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
	"github.com/Mobtale/mobtale-backend/internal/session/repository"
	"github.com/Mobtale/mobtale-backend/internal/session/rules"
)

func (s *Sessions) AuthenticateSession(ctx context.Context, token string) (models.SessionIdentity, error) {
	if token == "" {
		return models.SessionIdentity{}, models.ErrInvalidSession
	}
	return repository.FindSessionByTokenHash(ctx, s.pool, rules.HashToken(token))
}
