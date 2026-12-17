package rules

import (
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// TransactionOf shows one wallet entry as history. Entries of kinds wallets
// do not show are left out, and ok is false.
func TransactionOf(e ledgermodels.HistoryEntry, creditValuePaise int64) (models.Transaction, bool) {
	kind, ok := TransactionTypeOf(e.Kind)
	if !ok {
		return models.Transaction{}, false
	}
	brand, _ := e.Metadata[models.MetadataBrandName].(string)
	orderRef, _ := e.Metadata[models.MetadataOrderRef].(string)
	return models.Transaction{
		ID:            "ctx_" + strconv.FormatInt(e.EntryID, 10),
		Type:          kind,
		AmountCredits: CreditsOf(e.Amount, creditValuePaise),
		BrandName:     brand,
		OrderRef:      orderRef,
		CreatedAt:     e.CreatedAt,
	}, true
}
