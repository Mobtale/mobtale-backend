package rules

import "github.com/Mobtale/mobtale-backend/internal/support/models"

func IsTopic(topic string) bool {
	switch topic {
	case models.TopicIntegration, models.TopicPayments, models.TopicCampaigns, models.TopicAccount, models.TopicOther:
		return true
	}
	return false
}
