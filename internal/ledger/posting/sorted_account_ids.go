package posting

import (
	"sort"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// Locking accounts in ascending id order prevents deadlocks between concurrent posts.
func SortedAccountIDs(entries []models.Entry) []int64 {
	seen := map[int64]bool{}
	var ids []int64
	for _, e := range entries {
		if !seen[e.AccountID] {
			seen[e.AccountID] = true
			ids = append(ids, e.AccountID)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}
