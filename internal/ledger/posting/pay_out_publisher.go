package posting

import "github.com/Mobtale/mobtale-backend/internal/ledger/models"

// PayOutPublisher moves money sent to a publisher into its settlement
// account, out of what users redeemed with it and out of its revenue share.
// Either part may be zero, not both.
func PayOutPublisher(redeemedCreditsID, publisherPayableID, settlementID, fromRedeemed, fromPayable int64) ([]models.Entry, error) {
	if fromRedeemed < 0 || fromPayable < 0 || fromRedeemed+fromPayable <= 0 {
		return nil, models.ErrNonPositiveAmount
	}
	var entries []models.Entry
	if fromRedeemed > 0 {
		entries = append(entries, models.Entry{AccountID: redeemedCreditsID, Amount: -fromRedeemed})
	}
	if fromPayable > 0 {
		entries = append(entries, models.Entry{AccountID: publisherPayableID, Amount: -fromPayable})
	}
	return append(entries, models.Entry{AccountID: settlementID, Amount: fromRedeemed + fromPayable}), nil
}
