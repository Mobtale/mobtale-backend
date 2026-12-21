package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

type publisherBlockedBrandResponse struct {
	BrandID   string    `json:"brandId"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	BlockedAt time.Time `json:"blockedAt"`
}

func newPublisherBlockedBrandResponse(b models.BlockedBrand) publisherBlockedBrandResponse {
	return publisherBlockedBrandResponse{BrandID: b.BrandID, Name: b.Name, Category: b.Category, BlockedAt: b.BlockedAt.UTC()}
}
