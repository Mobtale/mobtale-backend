package handlers

import "github.com/Mobtale/mobtale-backend/internal/events/models"

type batchResultResponse struct {
	Accepted   int `json:"accepted"`
	Duplicates int `json:"duplicates"`
}

func newBatchResultResponse(r models.BatchResult) batchResultResponse {
	return batchResultResponse{Accepted: r.Accepted, Duplicates: r.Duplicates}
}
