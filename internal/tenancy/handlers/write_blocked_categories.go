package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

type blockedCategoriesResponse struct {
	Categories []string                  `json:"categories"`
	Items      []blockedCategoryResponse `json:"items"`
}

// writeBlockedCategories answers with every category there is and the ones blocked.
func writeBlockedCategories(w http.ResponseWriter, blocked []models.BlockedCategory) {
	httpx.WriteJSON(w, http.StatusOK, blockedCategoriesResponse{Categories: models.BrandCategories, Items: mapEach(blocked, newBlockedCategoryResponse)})
}
