package services

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/repository"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/rules"
)

// SetEndpoint points a publisher's webhooks for one environment at url,
// retiring the endpoint it had. The new endpoint has a new signing secret,
// returned here. Events not yet sent go to the new endpoint.
func (w *Webhooks) SetEndpoint(ctx context.Context, publisherID, environment, url string, now time.Time) (models.CreatedEndpoint, error) {
	if !rules.IsEnvironment(environment) {
		return models.CreatedEndpoint{}, models.ErrInvalidEnvironment
	}
	if err := rules.ValidateEndpointURL(url, w.settings.AllowInsecureURLs, w.settings.AllowPrivateAddresses); err != nil {
		return models.CreatedEndpoint{}, err
	}
	e := models.Endpoint{ID: rules.NewEndpointID(), PublisherID: publisherID, Environment: environment, URL: url, CreatedAt: now}
	err := pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		if err := repository.RetireEndpoint(ctx, tx, publisherID, environment, now); err != nil {
			return err
		}
		return repository.InsertEndpoint(ctx, tx, e)
	})
	if err != nil {
		return models.CreatedEndpoint{}, err
	}
	return models.CreatedEndpoint{Endpoint: e, Secret: rules.EndpointSecret(w.settings.SigningKey, e.ID)}, nil
}
