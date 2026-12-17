package rules

import "github.com/Mobtale/mobtale-backend/internal/verification/models"

func ValidateCompleteRequest(req models.CompleteRequest) error {
	if req.StartToken == "" {
		return models.ErrMissingStartToken
	}
	if req.IdempotencyKey == "" || len(req.IdempotencyKey) > models.MaxIdempotencyKeyLength {
		return models.ErrInvalidIdempotencyKey
	}
	return nil
}
