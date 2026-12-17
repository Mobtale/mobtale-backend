package handlers

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

func SessionFrom(ctx context.Context) (models.SessionIdentity, bool) {
	session, ok := ctx.Value(sessionContextKey{}).(models.SessionIdentity)
	return session, ok
}
