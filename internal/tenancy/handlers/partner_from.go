package handlers

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func PartnerFrom(ctx context.Context) (models.PartnerIdentity, bool) {
	partner, ok := ctx.Value(partnerContextKey{}).(models.PartnerIdentity)
	return partner, ok
}
