package rules

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestCheckTransactionFilter(t *testing.T) {
	known := []string{"verified", "rejected"}
	cases := []struct {
		filter models.TransactionFilter
		ok     bool
	}{
		{models.TransactionFilter{}, true},
		{models.TransactionFilter{Status: "verified", Environment: "live"}, true},
		{models.TransactionFilter{Environment: "sandbox", Limit: 10}, true},
		{models.TransactionFilter{Status: "pending"}, false},
		{models.TransactionFilter{Environment: "prod"}, false},
		{models.TransactionFilter{Limit: -1}, false},
	}
	for _, c := range cases {
		if err := CheckTransactionFilter(c.filter, known); (err == nil) != c.ok {
			t.Errorf("CheckTransactionFilter(%+v) = %v, want ok %v", c.filter, err, c.ok)
		}
	}
}
