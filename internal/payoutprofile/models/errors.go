package models

import "errors"

var (
	ErrNotFound             = errors.New("payout profile: not found")
	ErrNotOwner             = errors.New("payout profile: only a team owner may change payout details")
	ErrInvalidAccountHolder = errors.New("payout profile: the account holder's name must be 2 to 120 characters")
	ErrInvalidAddress       = errors.New("payout profile: the registered address must be 10 to 300 characters")
	ErrInvalidAccountNumber = errors.New("payout profile: the account number must be 9 to 18 digits")
	ErrInvalidIFSC          = errors.New("payout profile: the IFSC must be 4 letters, a 0 and 6 letters or digits")
	ErrInvalidPAN           = errors.New("payout profile: the PAN must be 5 letters, 4 digits and a letter")
	ErrInvalidGSTIN         = errors.New("payout profile: the GSTIN must be 15 characters and contain the PAN")
	ErrUnreadable           = errors.New("payout profile: the stored details could not be opened with the current key")
)
