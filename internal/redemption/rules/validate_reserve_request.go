package rules

import (
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

// ValidateReserveRequest checks the order and amount. The partnerUserRef is
// checked where users live.
func ValidateReserveRequest(req models.ReserveRequest) error {
	if n := utf8.RuneCountInString(req.OrderRef); n < 1 || n > models.MaxOrderRefLength {
		return models.ErrInvalidOrderRef
	}
	if req.AmountCredits < 1 {
		return models.ErrInvalidAmount
	}
	return nil
}
