package app

import (
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
	webhookservices "github.com/Mobtale/mobtale-backend/internal/webhooks/services"
)

// WebhookNotices turns verification's and redemption's reports into outbox
// events for the publisher, naming users by the partner's own ref.
type WebhookNotices struct {
	Webhooks *webhookservices.Webhooks
	Sessions *sessionservices.Sessions
}

// NewWebhookNotices is nil when webhooks are off.
func NewWebhookNotices(webhooks *webhookservices.Webhooks, sessions *sessionservices.Sessions) *WebhookNotices {
	if webhooks == nil {
		return nil
	}
	return &WebhookNotices{Webhooks: webhooks, Sessions: sessions}
}
