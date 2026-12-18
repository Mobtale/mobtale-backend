package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	creditmodels "github.com/Mobtale/mobtale-backend/internal/credits/models"
	creditservices "github.com/Mobtale/mobtale-backend/internal/credits/services"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
)

// NewCredits builds the wallet; reservations says what redemptions hold.
func NewCredits(pool *pgxpool.Pool, cfg config.Config, reservations creditmodels.Reservations) *creditservices.Credits {
	return creditservices.NewCredits(ledgerservices.NewLedger(pool), creditmodels.Settings{
		CreditValuePaise:          cfg.Credits.ValuePaise,
		CreditName:                cfg.Credits.Name,
		CreditIconURL:             cfg.Credits.IconURL,
		PublisherShareBasisPoints: int64(cfg.Credits.PublisherShareBasisPoints),
		PageSizeDefault:           cfg.Credits.HistoryPageSizeDefault,
		PageSizeMax:               cfg.Credits.HistoryPageSizeMax,
	}, reservations)
}
