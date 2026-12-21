package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

type brandResponse struct {
	BrandID   string    `json:"brandId"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	CreatedAt time.Time `json:"createdAt"`
}

func newBrandResponse(b models.Brand) brandResponse {
	return brandResponse{BrandID: b.ID, Name: b.Name, Category: b.Category, CreatedAt: b.CreatedAt}
}
