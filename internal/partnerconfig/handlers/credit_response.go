package handlers

import "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"

type creditResponse struct {
	Name       string `json:"name"`
	IconURL    string `json:"iconUrl,omitempty"`
	ValuePaise int64  `json:"valuePaise"`
}

func newCreditResponse(c models.Credit) creditResponse {
	return creditResponse{Name: c.Name, IconURL: c.IconURL, ValuePaise: c.ValuePaise}
}
