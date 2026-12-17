package rules

import (
	"cmp"
	"math/bits"
	"slices"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

// RankCandidates orders candidates best first, in a new slice: the highest
// price per engagement first; at the same price, the one that has spent the
// smallest share of its daily budget, so equal campaigns take turns; then by
// campaign id so the order is stable.
func RankCandidates(candidates []models.Candidate) []models.Candidate {
	ranked := slices.Clone(candidates)
	slices.SortFunc(ranked, func(a, b models.Candidate) int {
		if c := cmp.Compare(b.PricePaise, a.PricePaise); c != 0 {
			return c
		}
		if c := compareDailyShareSpent(a, b); c != 0 {
			return c
		}
		return cmp.Compare(a.CampaignID, b.CampaignID)
	})
	return ranked
}

// compareDailyShareSpent compares spentA/dailyA with spentB/dailyB by cross
// multiplying in 128 bits, so large budgets cannot overflow. No daily budget
// counts as nothing spent.
func compareDailyShareSpent(a, b models.Candidate) int {
	spentA, dailyA := dailyShare(a)
	spentB, dailyB := dailyShare(b)
	hiA, loA := bits.Mul64(spentA, dailyB)
	hiB, loB := bits.Mul64(spentB, dailyA)
	if c := cmp.Compare(hiA, hiB); c != 0 {
		return c
	}
	return cmp.Compare(loA, loB)
}

func dailyShare(c models.Candidate) (spentPaise, dailyPaise uint64) {
	if c.DailyBudgetPaise == nil || *c.DailyBudgetPaise <= 0 {
		return 0, 1
	}
	return uint64(max(c.SpentTodayPaise, 0)), uint64(*c.DailyBudgetPaise)
}
