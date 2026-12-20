package handlers

import "github.com/Mobtale/mobtale-backend/internal/payouts/models"

type payoutHistoryResponse struct {
	Items      []payoutRecordResponse `json:"items"`
	NextCursor string                 `json:"nextCursor,omitempty"`
}

func newPayoutHistoryResponse(page models.PayoutPage) payoutHistoryResponse {
	items := make([]payoutRecordResponse, 0, len(page.Items))
	for _, p := range page.Items {
		items = append(items, newPayoutRecordResponse(p))
	}
	return payoutHistoryResponse{Items: items, NextCursor: page.NextCursor}
}
