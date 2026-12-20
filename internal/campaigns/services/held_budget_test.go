package services_test

import (
	"context"
	"sync"

	"github.com/jackc/pgx/v5"
)

// heldBudget stands in for decisioning: tests set how much each of the
// fixture brand's campaigns still holds for gigs in progress. Other packages'
// campaigns share the test database, so it reports theirs as held, and a
// refund run here never touches them.
type heldBudget struct {
	brandID string
	mu      sync.Mutex
	paise   map[string]int64
}

func (h *heldBudget) HeldPaiseInTx(ctx context.Context, tx pgx.Tx, campaignID string) (int64, error) {
	var brandID string
	if err := tx.QueryRow(ctx, `SELECT brand_id FROM campaigns WHERE id = $1`, campaignID).Scan(&brandID); err != nil {
		return 0, err
	}
	if brandID != h.brandID {
		return 1, nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.paise[campaignID], nil
}

func (h *heldBudget) set(campaignID string, paise int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.paise == nil {
		h.paise = map[string]int64{}
	}
	h.paise[campaignID] = paise
}
