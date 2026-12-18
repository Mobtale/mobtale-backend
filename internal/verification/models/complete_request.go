package models

type CompleteRequest struct {
	EngagementID   string
	StartToken     string
	AnswerOptionID string
	IdempotencyKey string
}
