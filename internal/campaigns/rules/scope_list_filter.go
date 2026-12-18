package rules

import "github.com/Mobtale/mobtale-backend/internal/campaigns/models"

// ScopeListFilter narrows f to what v may see. A brand viewer's own brand
// replaces whatever the request asked for.
func ScopeListFilter(f models.ListFilter, v models.Viewer) models.ListFilter {
	if v.BrandID != "" {
		f.BrandID = v.BrandID
	}
	return f
}
