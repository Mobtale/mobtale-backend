package handlers

import "github.com/Mobtale/mobtale-backend/internal/tenancy/models"

// brandChoiceResponse is all a publisher learns about a brand: enough to
// pick it to block.
type brandChoiceResponse struct {
	BrandID string `json:"brandId"`
	Name    string `json:"name"`
}

func newBrandChoiceResponse(b models.Brand) brandChoiceResponse {
	return brandChoiceResponse{BrandID: b.ID, Name: b.Name}
}
