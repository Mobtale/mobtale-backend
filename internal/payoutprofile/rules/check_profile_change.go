package rules

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
)

var (
	accountNumberPattern = regexp.MustCompile(`^[0-9]{9,18}$`)
	ifscPattern          = regexp.MustCompile(`^[A-Z]{4}0[A-Z0-9]{6}$`)
	panPattern           = regexp.MustCompile(`^[A-Z]{5}[0-9]{4}[A-Z]$`)
	gstinPattern         = regexp.MustCompile(`^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z][1-9A-Z]Z[0-9A-Z]$`)
)

// CheckProfileChange tidies c (spaces out of numbers, codes in capitals) and
// checks each detail's shape. A GSTIN must carry the same PAN.
func CheckProfileChange(c models.ProfileChange) (models.ProfileChange, error) {
	tidy := models.ProfileChange{
		AccountHolderName: strings.Join(strings.Fields(c.AccountHolderName), " "),
		RegisteredAddress: strings.Join(strings.Fields(c.RegisteredAddress), " "),
		AccountNumber:     withoutSpaces(c.AccountNumber),
		IFSC:              strings.ToUpper(withoutSpaces(c.IFSC)),
		PAN:               strings.ToUpper(withoutSpaces(c.PAN)),
		GSTIN:             strings.ToUpper(withoutSpaces(c.GSTIN)),
	}
	if n := utf8.RuneCountInString(tidy.AccountHolderName); n < models.MinAccountHolderLength || n > models.MaxAccountHolderLength ||
		strings.IndexFunc(tidy.AccountHolderName, isHiddenCharacter) >= 0 {
		return models.ProfileChange{}, models.ErrInvalidAccountHolder
	}
	if n := utf8.RuneCountInString(tidy.RegisteredAddress); n < models.MinAddressLength || n > models.MaxAddressLength ||
		strings.IndexFunc(tidy.RegisteredAddress, isHiddenCharacter) >= 0 {
		return models.ProfileChange{}, models.ErrInvalidAddress
	}
	if !accountNumberPattern.MatchString(tidy.AccountNumber) {
		return models.ProfileChange{}, models.ErrInvalidAccountNumber
	}
	if !ifscPattern.MatchString(tidy.IFSC) {
		return models.ProfileChange{}, models.ErrInvalidIFSC
	}
	if !panPattern.MatchString(tidy.PAN) {
		return models.ProfileChange{}, models.ErrInvalidPAN
	}
	if tidy.GSTIN != "" && (!gstinPattern.MatchString(tidy.GSTIN) || tidy.GSTIN[2:12] != tidy.PAN) {
		return models.ProfileChange{}, models.ErrInvalidGSTIN
	}
	return tidy, nil
}
