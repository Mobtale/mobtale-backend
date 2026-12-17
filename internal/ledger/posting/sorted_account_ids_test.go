package posting

import (
	"slices"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

func TestSortedAccountIDsAreUniqueAndAscending(t *testing.T) {
	got := SortedAccountIDs([]models.Entry{{AccountID: 5, Amount: 1}, {AccountID: 2, Amount: -1}, {AccountID: 5, Amount: 3}, {AccountID: 9, Amount: -3}})
	if want := []int64{2, 5, 9}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
