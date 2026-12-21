package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

type blockedCategoryResponse struct {
	Category  string    `json:"category"`
	BlockedAt time.Time `json:"blockedAt"`
}

func newBlockedCategoryResponse(c models.BlockedCategory) blockedCategoryResponse {
	return blockedCategoryResponse{Category: c.Category, BlockedAt: c.BlockedAt.UTC()}
}
