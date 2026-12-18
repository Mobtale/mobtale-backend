package handlers

import "github.com/Mobtale/mobtale-backend/internal/payouts/models"

type payableResponse struct {
	PublisherID       string `json:"publisherId"`
	OwedPaise         int64  `json:"owedPaise"`
	RedeemedPaise     int64  `json:"redeemedPaise"`
	RevenueSharePaise int64  `json:"revenueSharePaise"`
	PaidOutPaise      int64  `json:"paidOutPaise"`
}

func newPayableResponse(p models.Payable) payableResponse {
	return payableResponse{
		PublisherID: p.PublisherID, OwedPaise: p.OwedPaise, RedeemedPaise: p.RedeemedPaise,
		RevenueSharePaise: p.RevenueSharePaise, PaidOutPaise: p.PaidOutPaise,
	}
}
