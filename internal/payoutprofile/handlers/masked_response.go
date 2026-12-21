package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
)

type maskedResponse struct {
	PublisherID       string    `json:"publisherId"`
	AccountHolderName string    `json:"accountHolderName"`
	RegisteredAddress string    `json:"registeredAddress"`
	AccountLast4      string    `json:"accountNumberLast4"`
	IFSC              string    `json:"ifsc"`
	PANLast4          string    `json:"panLast4"`
	GSTINLast4        string    `json:"gstinLast4,omitempty"`
	UpdatedAt         time.Time `json:"updatedAt"`
	UpdatedByName     string    `json:"updatedByName"`
}

func newMaskedResponse(p models.MaskedProfile) maskedResponse {
	return maskedResponse{
		PublisherID: p.PublisherID, AccountHolderName: p.AccountHolderName, RegisteredAddress: p.RegisteredAddress, AccountLast4: p.AccountLast4, IFSC: p.IFSC,
		PANLast4: p.PANLast4, GSTINLast4: p.GSTINLast4, UpdatedAt: p.UpdatedAt, UpdatedByName: p.UpdatedByName,
	}
}
