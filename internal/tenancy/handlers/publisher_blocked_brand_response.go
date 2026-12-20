package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

type publisherBlockedBrandResponse struct {
	BrandID   string    `json:"brandId"`
	Name      string    `json:"name"`
	BlockedAt time.Time `json:"blockedAt"`
}

func newPublisherBlockedBrandResponse(b models.BlockedBrand) publisherBlockedBrandResponse {
	return publisherBlockedBrandResponse{BrandID: b.BrandID, Name: b.Name, BlockedAt: b.BlockedAt.UTC()}
}
