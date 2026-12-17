package rules

import "github.com/Mobtale/mobtale-backend/internal/decisioning/models"

// RankOffers orders offers as RankCandidates orders their campaigns.
func RankOffers(offers []models.Offer) []models.Offer {
	byCampaign := make(map[string]models.Offer, len(offers))
	candidates := make([]models.Candidate, len(offers))
	for i, o := range offers {
		byCampaign[o.Candidate.CampaignID] = o
		candidates[i] = o.Candidate
	}
	ranked := make([]models.Offer, 0, len(offers))
	for _, c := range RankCandidates(candidates) {
		ranked = append(ranked, byCampaign[c.CampaignID])
	}
	return ranked
}
