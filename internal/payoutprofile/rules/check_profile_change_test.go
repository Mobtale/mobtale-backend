package rules

import (
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
)

func validChange() models.ProfileChange {
	return models.ProfileChange{AccountHolderName: " Shoply   Media ", RegisteredAddress: "12 Test Lane,\n  Siliguri 734001", AccountNumber: "0001-2345 6789", IFSC: "test0abc123", PAN: "abcde1234f", GSTIN: "27abcde1234f1z5"}
}

func TestCheckProfileChangeTidiesAValidChange(t *testing.T) {
	got, err := CheckProfileChange(validChange())
	want := models.ProfileChange{AccountHolderName: "Shoply Media", RegisteredAddress: "12 Test Lane, Siliguri 734001", AccountNumber: "000123456789", IFSC: "TEST0ABC123", PAN: "ABCDE1234F", GSTIN: "27ABCDE1234F1Z5"}
	if err != nil || got != want {
		t.Fatalf("got %+v, %v", got, err)
	}
	noGSTIN := validChange()
	noGSTIN.GSTIN = ""
	if _, err := CheckProfileChange(noGSTIN); err != nil {
		t.Fatalf("no GSTIN: %v", err)
	}
}

func TestCheckProfileChangeRefusesEachBadDetail(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*models.ProfileChange)
		want   error
	}{
		{"short name", func(c *models.ProfileChange) { c.AccountHolderName = "S" }, models.ErrInvalidAccountHolder},
		{"control in name", func(c *models.ProfileChange) { c.AccountHolderName = "Shop\x00ly" }, models.ErrInvalidAccountHolder},
		{"right-to-left override in name", func(c *models.ProfileChange) { c.AccountHolderName = "Shoply \u202eaideM" }, models.ErrInvalidAccountHolder},
		{"control in address", func(c *models.ProfileChange) { c.RegisteredAddress = "12 Test Lane\x07, Siliguri 734001" }, models.ErrInvalidAddress},
		{"zero-width space in address", func(c *models.ProfileChange) { c.RegisteredAddress = "12 Test\u200b Lane, Siliguri 734001" }, models.ErrInvalidAddress},
		{"short address", func(c *models.ProfileChange) { c.RegisteredAddress = "Siliguri" }, models.ErrInvalidAddress},
		{"letters in account", func(c *models.ProfileChange) { c.AccountNumber = "0001234567AB" }, models.ErrInvalidAccountNumber},
		{"short account", func(c *models.ProfileChange) { c.AccountNumber = "12345678" }, models.ErrInvalidAccountNumber},
		{"long account", func(c *models.ProfileChange) { c.AccountNumber = "1234567890123456789" }, models.ErrInvalidAccountNumber},
		{"IFSC without the 0", func(c *models.ProfileChange) { c.IFSC = "TEST1ABC123" }, models.ErrInvalidIFSC},
		{"PAN shape", func(c *models.ProfileChange) { c.PAN = "ABCD12345F" }, models.ErrInvalidPAN},
		{"GSTIN shape", func(c *models.ProfileChange) { c.GSTIN = "27ABCDE1234F1X5" }, models.ErrInvalidGSTIN},
		{"GSTIN of another PAN", func(c *models.ProfileChange) { c.GSTIN = "27ZYXWV9876A1Z5" }, models.ErrInvalidGSTIN},
	} {
		c := validChange()
		tc.change(&c)
		if _, err := CheckProfileChange(c); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, err, tc.want)
		}
	}
}
