package posting

import "github.com/Mobtale/mobtale-backend/internal/ledger/models"

const fullShareBasisPoints = 10000

// The user reward comes off the top; the publisher gets publisherBasisPoints of the
// rest; Mobtale keeps the remainder, including any rounding, so parts always add up.
func SplitEngagement(pricePaise, userCredits, publisherBasisPoints int64) (models.EngagementSplit, error) {
	if pricePaise <= 0 || userCredits < 0 || userCredits > pricePaise {
		return models.EngagementSplit{}, models.ErrInvalidSplit
	}
	if publisherBasisPoints < 0 || publisherBasisPoints > fullShareBasisPoints {
		return models.EngagementSplit{}, models.ErrInvalidSplit
	}
	net := pricePaise - userCredits
	publisherShare := net * publisherBasisPoints / fullShareBasisPoints
	return models.EngagementSplit{
		PricePaise:     pricePaise,
		UserCredits:    userCredits,
		PublisherShare: publisherShare,
		MobtaleShare:   net - publisherShare,
	}, nil
}
