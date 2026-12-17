package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

// brandNamesOf reads the brand name of every candidate, keyed by brand id.
func (s *Decisioning) brandNamesOf(ctx context.Context, candidates []models.Candidate) (map[string]string, error) {
	if len(candidates) == 0 {
		return nil, nil
	}
	ids := make([]string, len(candidates))
	for i, c := range candidates {
		ids[i] = c.BrandID
	}
	names, err := s.brands.BrandNames(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("read brand names: %w", err)
	}
	for _, id := range ids {
		if _, ok := names[id]; !ok {
			return nil, fmt.Errorf("brand %s of a servable campaign is missing", id)
		}
	}
	return names, nil
}
