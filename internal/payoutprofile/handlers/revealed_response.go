package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
)

type revealedResponse struct {
	PublisherID       string    `json:"publisherId"`
	AccountHolderName string    `json:"accountHolderName"`
	RegisteredAddress string    `json:"registeredAddress"`
	AccountNumber     string    `json:"accountNumber"`
	IFSC              string    `json:"ifsc"`
	PAN               string    `json:"pan"`
	GSTIN             string    `json:"gstin,omitempty"`
	UpdatedAt         time.Time `json:"updatedAt"`
	UpdatedByName     string    `json:"updatedByName"`
}

func newRevealedResponse(p models.Profile) revealedResponse {
	return revealedResponse{
		PublisherID: p.PublisherID, AccountHolderName: p.AccountHolderName, RegisteredAddress: p.RegisteredAddress, AccountNumber: p.AccountNumber, IFSC: p.IFSC,
		PAN: p.PAN, GSTIN: p.GSTIN, UpdatedAt: p.UpdatedAt, UpdatedByName: p.UpdatedByName,
	}
}
