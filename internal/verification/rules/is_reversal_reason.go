package rules

import "github.com/Mobtale/mobtale-backend/internal/verification/models"

func IsReversalReason(reason string) bool {
	switch reason {
	case models.ReversalFraud, models.ReversalBrandRefund, models.ReversalMistake:
		return true
	}
	return false
}
