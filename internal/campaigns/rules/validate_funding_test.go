package rules_test

import (
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestValidateFunding(t *testing.T) {
	if err := rules.ValidateFunding(50000, "invoice-17"); err != nil {
		t.Fatal(err)
	}
	wantErr(t, "zero amount", rules.ValidateFunding(0, "k"), models.ErrInvalidFunding)
	wantErr(t, "negative amount", rules.ValidateFunding(-1, "k"), models.ErrInvalidFunding)
	wantErr(t, "no key", rules.ValidateFunding(1, ""), models.ErrInvalidFunding)
	wantErr(t, "key too long", rules.ValidateFunding(1, strings.Repeat("k", 129)), models.ErrInvalidFunding)
}
