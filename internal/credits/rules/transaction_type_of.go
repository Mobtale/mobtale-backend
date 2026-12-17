package rules

import "github.com/Mobtale/mobtale-backend/internal/credits/models"

// TransactionTypeOf names a ledger kind the way wallet history shows it. A
// kind credits do not know is left out of history, and ok is false.
func TransactionTypeOf(kind string) (string, bool) {
	switch kind {
	case models.LedgerKindEngagement, models.LedgerKindSandboxEngagement:
		return models.TransactionEarned, true
	case models.LedgerKindRedeem:
		return models.TransactionRedeemed, true
	case models.LedgerKindReversal:
		return models.TransactionReversed, true
	case models.LedgerKindExpiry:
		return models.TransactionExpired, true
	}
	return "", false
}
