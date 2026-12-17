package rules

import "github.com/Mobtale/mobtale-backend/internal/decisioning/models"

// contractMaxGigs is the most gigs one ad request may ask for in api/openapi.yaml.
const contractMaxGigs = 3

// ResolveMaxGigs checks what the SDK asked for against the contract, then
// holds it to the configured limit. No number means the limit.
func ResolveMaxGigs(requested *int, limit int) (int, error) {
	if requested == nil {
		return limit, nil
	}
	if *requested < 1 || *requested > contractMaxGigs {
		return 0, models.ErrInvalidMaxGigs
	}
	return min(*requested, limit), nil
}
