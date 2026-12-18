package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/services"
)

// Partner serves the routes a partner uses, with its API secret, to read and
// set where its own webhooks go.
type Partner struct {
	webhooks     *services.Webhooks
	log          *slog.Logger
	maxBodyBytes int64
	ownerFrom    OwnerFunc
}

func NewPartner(webhooks *services.Webhooks, log *slog.Logger, maxBodyBytes int64, ownerFrom OwnerFunc) *Partner {
	return &Partner{webhooks: webhooks, log: log, maxBodyBytes: maxBodyBytes, ownerFrom: ownerFrom}
}
