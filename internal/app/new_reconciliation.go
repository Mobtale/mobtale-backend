package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	creditmodels "github.com/Mobtale/mobtale-backend/internal/credits/models"
	creditrules "github.com/Mobtale/mobtale-backend/internal/credits/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	reconciliationmodels "github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
	reconciliationservices "github.com/Mobtale/mobtale-backend/internal/reconciliation/services"
)

// NewReconciliation checks engagements and redemptions against the ledger
// postings credits makes for them, read through the keys credits writes.
func NewReconciliation(pool *pgxpool.Pool, cfg config.Config) *reconciliationservices.Reconciliation {
	return reconciliationservices.NewReconciliation(pool, reconciliationmodels.LedgerLinks{
		EngagementKeyPrefix: creditrules.EngagementKey(""),
		EngagementKinds:     []string{creditmodels.LedgerKindEngagement, creditmodels.LedgerKindSandboxEngagement},
		RedemptionKeyPrefix: creditrules.RedemptionKey(""),
		RedemptionKind:      creditmodels.LedgerKindRedeem,
		WalletAccountType:   ledgermodels.AccountUserCredits,
		ReversalKeyPrefix:   creditrules.ReversalKey(creditrules.EngagementKey("")),
		ReversalKind:        creditmodels.LedgerKindReversal,
	}, reconciliationmodels.Settings{
		CreditValuePaise:  cfg.Credits.ValuePaise,
		Lookback:          cfg.Worker.ReconciliationLookback,
		MaxIssuesPerCheck: cfg.Worker.ReconciliationMaxIssues,
	})
}
