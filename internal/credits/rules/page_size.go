package rules

import "github.com/Mobtale/mobtale-backend/internal/credits/models"

// PageSize is limit cut to the maximum, or the default when limit is 0.
func PageSize(limit int, s models.Settings) (int, error) {
	switch {
	case limit < 0:
		return 0, models.ErrInvalidLimit
	case limit == 0:
		return s.PageSizeDefault, nil
	case limit > s.PageSizeMax:
		return s.PageSizeMax, nil
	}
	return limit, nil
}
