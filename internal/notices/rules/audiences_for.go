package rules

import "github.com/Mobtale/mobtale-backend/internal/notices/models"

// AudiencesFor is which announcements a viewer of an audience sees: those
// for everyone and those for their own audience. Mobtale's own users, with
// no audience, see them all.
func AudiencesFor(audience string) []string {
	if audience == "" {
		return []string{models.AudienceEveryone, models.AudienceBrands, models.AudiencePublishers}
	}
	return []string{models.AudienceEveryone, audience}
}
