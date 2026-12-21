package rules

import "github.com/Mobtale/mobtale-backend/internal/support/models"

func IsStatus(status string) bool {
	switch status {
	case models.StatusOpen, models.StatusAnswered, models.StatusClosed:
		return true
	}
	return false
}
