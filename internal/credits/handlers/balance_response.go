package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
)

type creditDefinition struct {
	Name       string `json:"name"`
	IconURL    string `json:"iconUrl,omitempty"`
	ValuePaise int64  `json:"valuePaise"`
}

type balanceResponse struct {
	BalanceCredits   int64            `json:"balanceCredits"`
	ReservedCredits  int64            `json:"reservedCredits"`
	AvailableCredits int64            `json:"availableCredits"`
	Credit           creditDefinition `json:"credit"`
	AsOf             time.Time        `json:"asOf"`
}

func newBalanceResponse(b models.Balance, s models.Settings) balanceResponse {
	return balanceResponse{
		BalanceCredits:   b.BalanceCredits,
		ReservedCredits:  b.ReservedCredits,
		AvailableCredits: b.AvailableCredits,
		Credit:           creditDefinition{Name: s.CreditName, IconURL: s.CreditIconURL, ValuePaise: s.CreditValuePaise},
		AsOf:             b.AsOf.UTC(),
	}
}
