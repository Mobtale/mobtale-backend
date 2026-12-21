package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
	"github.com/Mobtale/mobtale-backend/internal/session/repository"
	"github.com/Mobtale/mobtale-backend/internal/session/rules"
)

func (s *Sessions) CreateSession(ctx context.Context, partner models.Partner, partnerUserRef string) (models.IssuedSession, error) {
	if err := rules.ValidatePartnerUserRef(partnerUserRef); err != nil {
		return models.IssuedSession{}, err
	}
	token := rules.NewToken()
	issued := models.IssuedSession{
		SessionID:   rules.NewID(models.IDPrefixSession),
		Token:       token,
		Environment: partner.Environment,
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		byApp, err := repository.CountRecentSessionsByApp(ctx, tx, partner.AppID, s.settings.RateWindow)
		if err != nil {
			return err
		}
		if err := rules.CheckRateLimit(byApp, s.settings.PerAppLimit); err != nil {
			return err
		}
		userID, err := repository.UpsertPartnerUser(ctx, tx, rules.NewID(models.IDPrefixPartnerUser), partner.PublisherID, partner.Environment, partnerUserRef)
		if err != nil {
			return err
		}
		byUser, err := repository.CountRecentSessionsByUser(ctx, tx, userID, s.settings.RateWindow)
		if err != nil {
			return err
		}
		if err := rules.CheckRateLimit(byUser, s.settings.PerUserLimit); err != nil {
			return err
		}
		issued.ExpiresAt, err = repository.InsertSession(ctx, tx, models.NewSession{
			ID:            issued.SessionID,
			PartnerUserID: userID,
			PublisherID:   partner.PublisherID,
			AppID:         partner.AppID,
			CredentialID:  partner.CredentialID,
			Environment:   partner.Environment,
			TTL:           s.settings.TTL,
		}, rules.HashToken(token))
		if err != nil {
			return err
		}
		return repository.RecordDailyUser(ctx, tx, partner.PublisherID, partner.AppID, partner.Environment, userID, s.dayZone())
	})
	if err != nil {
		return models.IssuedSession{}, fmt.Errorf("create session: %w", err)
	}
	return issued, nil
}
