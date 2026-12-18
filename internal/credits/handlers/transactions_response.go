package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
)

type transactionResponse struct {
	TransactionID string    `json:"transactionId"`
	Type          string    `json:"type"`
	AmountCredits int64     `json:"amountCredits"`
	BrandName     string    `json:"brandName,omitempty"`
	OrderRef      string    `json:"orderRef,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
}

type transactionsResponse struct {
	Items      []transactionResponse `json:"items"`
	NextCursor string                `json:"nextCursor,omitempty"`
}

func newTransactionsResponse(page models.TransactionPage) transactionsResponse {
	items := make([]transactionResponse, len(page.Items))
	for i, t := range page.Items {
		items[i] = transactionResponse{
			TransactionID: t.ID, Type: t.Type, AmountCredits: t.AmountCredits,
			BrandName: t.BrandName, OrderRef: t.OrderRef, CreatedAt: t.CreatedAt.UTC(),
		}
	}
	return transactionsResponse{Items: items, NextCursor: page.NextCursor}
}
